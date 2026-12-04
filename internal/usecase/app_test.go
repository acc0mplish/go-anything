package usecase

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-anything/go-anything/internal/domain"
)

// fakeRunner answers from a fixed table keyed by case name.
type fakeRunner map[string]domain.AppCase

func (f fakeRunner) Do(c domain.AppCase) (domain.AppCase, error) {
	ans, ok := f[c.Name]
	if !ok {
		return domain.AppCase{}, errors.New("unreachable")
	}
	return ans, nil
}

func httpCase(name string) domain.AppCase {
	return domain.AppCase{Name: name, Kind: "http", Method: "GET", Path: "/x"}
}

func TestAppRecordCapturesAnswers(t *testing.T) {
	answers := fakeRunner{"h": {Status: 200, ResponseBody: `{"ok":true}`}}
	rec, err := AppRecord("svc", []domain.AppCase{httpCase("h")}, answers)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Cases[0].Status != 200 || rec.Cases[0].ResponseBody != `{"ok":true}` {
		t.Fatalf("answer not recorded: %+v", rec.Cases[0])
	}
}

func TestAppReplayPassesOnSameAnswer(t *testing.T) {
	rec := domain.AppRecording{Subject: "svc", Cases: []domain.AppCase{
		{Name: "h", Kind: "http", Method: "GET", Path: "/x", Status: 200, ResponseBody: "ok"},
	}}
	v, err := AppReplay(rec, fakeRunner{"h": {Status: 200, ResponseBody: "ok"}})
	if err != nil || !v.Passed() {
		t.Fatalf("same answer must pass: %+v err=%v", v, err)
	}
}

func TestAppReplayFlagsEachDifferingField(t *testing.T) {
	rec := domain.AppRecording{Subject: "svc", Cases: []domain.AppCase{
		{Name: "h", Kind: "http", Method: "GET", Path: "/x", Status: 200, ResponseBody: "ok"},
	}}
	v, _ := AppReplay(rec, fakeRunner{"h": {Status: 500, ResponseBody: "boom"}})
	if v.Passed() {
		t.Fatal("different status and body must fail")
	}
	whats := map[string]bool{}
	for _, m := range v.Mismatches {
		whats[m.What] = true
	}
	if !whats["status"] || !whats["body"] {
		t.Fatalf("both fields must be reported: %+v", v.Mismatches)
	}
}

func TestAppReplayCliExitCodeAndTrailingNewline(t *testing.T) {
	rec := domain.AppRecording{Subject: "tool", Cases: []domain.AppCase{
		{Name: "c", Kind: "cli", Argv: []string{"tool"}, ExitCode: 0, Stdout: "hi\n"},
	}}
	// trailing newline differences are not drift
	if v, _ := AppReplay(rec, fakeRunner{"c": {ExitCode: 0, Stdout: "hi"}}); !v.Passed() {
		t.Fatalf("trailing newline must not count: %+v", v)
	}
	if v, _ := AppReplay(rec, fakeRunner{"c": {ExitCode: 1, Stdout: "hi"}}); v.Passed() {
		t.Fatal("different exit code must fail")
	}
}

func TestAppReplayRunErrorIsMismatchNotPass(t *testing.T) {
	rec := domain.AppRecording{Subject: "svc", Cases: []domain.AppCase{httpCase("gone")}}
	rec.Cases[0].Status = 200
	v, err := AppReplay(rec, fakeRunner{}) // runner errors for unknown name
	if err != nil {
		t.Fatal(err)
	}
	if v.Passed() || len(v.Mismatches) != 1 || v.Mismatches[0].What != "run" {
		t.Fatalf("a case that cannot run must be a mismatch: %+v", v)
	}
}

func TestAppReplayRejectsInvalidRecording(t *testing.T) {
	if _, err := AppReplay(domain.AppRecording{}, fakeRunner{}); err == nil {
		t.Fatal("empty recording must be rejected")
	}
}

func TestSameFailure(t *testing.T) {
	cli := func(code int, stderr string) domain.AppCase {
		return domain.AppCase{Kind: "cli", ExitCode: code, Stderr: stderr}
	}
	rec := domain.AppRecording{Cases: []domain.AppCase{
		cli(1, "Traceback...\nModuleNotFoundError: no module named x\n"),
		cli(1, "Traceback...\nModuleNotFoundError: no module named x\n"),
	}}
	detail, ok := SameFailure(rec)
	if !ok || !strings.Contains(detail, "exit code 1") || !strings.Contains(detail, "ModuleNotFoundError") {
		t.Fatalf("two identical failures must warn: %q %v", detail, ok)
	}
	if _, ok := SameFailure(domain.AppRecording{Cases: []domain.AppCase{cli(1, "x")}}); ok {
		t.Fatal("one case is not a pattern")
	}
	mixed := domain.AppRecording{Cases: []domain.AppCase{cli(1, "a"), cli(1, "a"), cli(0, "")}}
	if _, ok := SameFailure(mixed); ok {
		t.Fatal("a passing case breaks the pattern")
	}
	twoErr := domain.AppRecording{Cases: []domain.AppCase{cli(1, "a"), cli(2, "a")}}
	if _, ok := SameFailure(twoErr); ok {
		t.Fatal("different exit codes are not the same failure")
	}
	ok2 := domain.AppRecording{Cases: []domain.AppCase{cli(0, "same"), cli(0, "same")}}
	if _, ok := SameFailure(ok2); ok {
		t.Fatal("identical successes are a fine recording")
	}
	http := domain.AppRecording{Cases: []domain.AppCase{
		{Kind: "http", Status: 500, ResponseBody: "boom"},
		{Kind: "http", Status: 500, ResponseBody: "boom"},
	}}
	if _, ok := SameFailure(http); !ok {
		t.Fatal("two identical 500s must warn")
	}
	http.Cases[1].ResponseBody = "different"
	if _, ok := SameFailure(http); ok {
		t.Fatal("different bodies are not the same failure")
	}
	http404 := domain.AppRecording{Cases: []domain.AppCase{
		{Kind: "http", Status: 404, ResponseBody: "no"},
		{Kind: "http", Status: 404, ResponseBody: "no"},
	}}
	if _, ok := SameFailure(http404); ok {
		t.Fatal("404 is a client answer, not a crash of the program")
	}
}
