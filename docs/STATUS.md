# 현재 작업 현황 (STATUS)

**세션 시작하면 이 문서를 먼저 읽는다.** 마지막 갱신: 2026-12-05. 수치는 표에 적은 날짜 기준이다.

- 전체 흐름: `WORKFLOW.md` · 용어: `TERMS.md` · 결과물: `WORK/Result/<작업-ID>/` · 작업 상태: `docs/task-id/<작업-ID>/state.json`
- 이전 진행 로그(316줄, 2026-11-22까지)는 `WORK/Backup/docs/STATUS.md`에 있다. Git 이력에도 남아 있다.

## 지금 하는 일

없음 — 아래 "다음 할 일"부터 시작한다.

## 방금 끝낸 일

| 작업 ID | 하는 일 | 결과 |
|---|---|---|
| `ra-sync` | **rust-anything 이슈 패치 이식**(2026-11-22 이후 825커밋 검토) — 겹치는 영역만 가져왔다: ① `name=regex` 정상화기 검증 강화 — 빈 문자열에 매칭되는 패턴(`\d*`·빈 패턴)과 내장 이름 충돌(`timestamps=x`)을 거부(rust-anything #1220) ② Python 시계 읽기 감지 — `time.monotonic`·`perf_counter` 계열 추가, `time.localtime`/`gmtime`/`ctime`/`asctime`(인자 없을 때)·`strftime`(인자 1개까지)을 인자 수까지 보고 판정(#1420) ③ JS — `crypto.randomInt`·`process.hrtime(.bigint)` 감지(#1390) ④ C — nondeterminism 감지 자체가 없던 것을 추가: `time` `clock_gettime` `gettimeofday` `timespec_get` `rand` `random` `arc4random`·rand48 계열(#1437·#1389) ⑤ Java — 마찬가지로 신설: `System.currentTimeMillis/nanoTime` `Math.random` `UUID.randomUUID` `ThreadLocalRandom` java.time `now()` `Calendar.getInstance` `Collections.shuffle`·인자 없는 `new Random()`/`new Date()`·`new SecureRandom`(#1363) ⑥ Go — 타입 체커로 해석한 호출에서 `time.Now/Since/Until`·`math/rand(/v2)`·`crypto/rand` 사용을 nondeterminism 위험으로 표시(#1479·#1416) ⑦ Go 맵 range 감지 — `for range`가 맵 위를 돌면 반복 순서가 무작위이므로 nondeterminism 위험. go/types로 정확히 맵만 잡아 `bitmap` 같은 슬라이스 이름 오탐이 없다(#1271) ⑧ BOM 건너뛰기 — Windows 편집기가 쓴 UTF-8 BOM을 `-extra-inputs` 파일·`package.json`·app record `-cases`·lift units·rbac 입력·analyze 비교 파일에서 제거(#954·#1023) ⑨ `app record` 동일 실패 경고 — 2개 이상 전 케이스가 같은 종류로 같은 내용의 실패(CLI: 같은 종료 코드+같은 stderr, HTTP: 같은 5xx/무응답+같은 본문)면 프로그램에 도달도 못한 것이므로 경고를 출력. usecase.SameFailure로 판정(#1143) | **완료** — 수정마다 그 수정이 없으면 실패하는 테스트를 붙였다. 검증: `gofmt -l .` 빈 목록·`go vet ./...` rc=0·`GOOS=windows`/`darwin` 빌드 rc=0·전체 `go test -race -count=1 ./...` 24패키지 중 23 ok(2026-12-05 실측). |
| `ga-port` | **eGov-anything 강점 이식** — 5가지를 새 옵션(기본 꺼짐)으로 가져왔다: ① 값 가리기 5종(`host_urls` `counts` `tokens` `session_ids` `oauth`) ② 요청 간격·재시도(`-delay-ms` `-retries` `-retry-delay-ms`) ③ 동시 요청 점검(`-concurrency`) ④ 연속 요청 점검(`-chains`) ⑤ 원본 라운드별 재기동(`-serve-original`) | **완료** — 종단간 실측 5건 전부 통과, 보안 점검 1건(MEDIUM 2건 수정), 코드 리뷰 1건(MEDIUM 1건 수리), 최종 검증은 아래 요약표 |


## 다음 할 일 (우선순위)

1. **이식 반영 뒤 릴리스 준비** — 버전·태그·릴리스는 사용자가 정한다. 지금 `version`은 `0.40.0` 그대로다.
2. **열린 이슈 18 잔여** — SIGINT/SIGTERM 처리(프로세스 그룹·CLI 점검 격리는 PR 12·23으로 반영됨).
3. **보류 기능** — `pace`(응답 뒤 대기)·`fresh`(작업 폴더 격리). 조건은 `docs/HARDENING.md`에 있다.
4. **리포트 예시 HTML 3개(`docs/reports/`)** — 옛 용어가 남아 있다. 다음 릴리스 때 다시 만든다.
5. **테스트 강건성 소소한 정리** — 동시 겹침 20ms 창 테스트(`refine_concurrent_test.go`)는 극단 부하에서 간헐 실패할 수 있다. 겹침 관측 재시도 전제로 고치면 좋다(등급 LOW). 재시도 분류 테스트의 `/proc` 경합은 2026-11-24 수리 완료.
6. **로컬·원격 `fix/issue-*` 브랜치 정리** — 내용은 다른 PR로 반영됐다. 지울지는 사용자 결정이다.

## 2026-11-23~24 세션 요약

- **WORK 폴더 체계**: 취소된 작업 `klic-cleanroom` 기록(43MB)·자기 분석 리포트·보안 확인서·루트의 실행 파일 등 126개 파일을 `WORK/Backup/`으로 옮겼다. 옮기기 전후 해시가 모두 같고 삭제는 0건이다.
- **문서를 다시 썼다**: `TERMS.md`, `WORKFLOW.md`, 이 `STATUS.md`, `CLAUDE.md`.
- **용어**: 한국어 문서·HTML 보고서 문구의 직역어를 표준 용어로 바꿨다(위반 107건 → 0건). `go test ./cmd/go-anything` 안에서 용어를 검사한다.
- **강점 이식(`ga-port`)**: 위 5가지 기능을 가져왔다. 검증: 매 단계 `go build`·`go vet`·`gofmt -l .`·골든 테스트(옵션 없는 실행의 stdout·`round-NN.json` 바이트 불변)·`GOOS=windows`/`darwin` 빌드 rc=0, 종단간 실측 5건(값 가리기·재시도·동시·연속·재기동) 전부 통과. 보안 점검에서 나온 MEDIUM 2건(원본 기동 실패 경로의 프로세스 정리 누락·에이전트 문서의 제어문자 이스케이프 누락)과 코드 리뷰에서 나온 MEDIUM 1건(`-normalize` 쉼표 목록이 쉼표 포함 사용자 정의 정규식이라는 기존 사용법을 깨던 것)은 전부 수정했다. 전체 검증은 아래 요약표.
- **커밋은 하지 않았다.** 저장소의 변경은 모두 작업 트리에만 있다.

## 상태 요약

| 항목 | 상태 | 근거 |
|---|---|---|
| 버전 | v0.40.0 | `version = "0.40.0"`, 태그 `v0.40.0` (이식분은 미릴리스) |
| main과 원격 | 같음 | `git rev-list --left-right --count main...origin/main` → `0 0` |
| 빌드·정적 검사 | 통과 | `go build ./...` rc=0, `go vet ./...` rc=0, `gofmt -l .` 빈 목록 — 2026-11-24 05:46 실측 |
| 테스트 | 통과 | 영향 4패키지(wiregen·usecase·domain·cmd) rc=0, 골든 rc=0, **전체 `go test -race -count=1 ./...` rc=0(24패키지 전부 ok)** — 2026-11-24 06:01 실측 |
| 열린 이슈 | 1개 (#18) | `gh issue list` 2026-11-23 |
| 취소된 작업 | `klic-cleanroom` | `WORK/Backup/docs/task-id/klic-cleanroom/` |

## 사용자가 결정할 사항 (진행을 막지 않는다)

1. **커밋·푸시 여부** — 2026-11-23~24 변경은 커밋하지 않았다. `git status`로 확인한 뒤 반영한다.
2. **릴리스** — 이식한 기능을 어느 버전으로 낼지.
3. **결과물 공유 방법** — `WORK/`는 Git에 커밋하지 않는다. 근거 자료를 올려야 한다면 방법을 정해야 한다.
4. **브랜치 정리** — 로컬·원격 `fix/issue-*` 브랜치를 지울지.
