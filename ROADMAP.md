# xli Stable Release Roadmap

> `xli` 를 stable (`v1.0`) 로 릴리즈하기 위한 진행 계획.
> 미들웨어 + 중첩 context + strict flag/arg positioning 이라는 설계 정체성을 유지하면서,
> (1) 반쯤 만든 기능 마무리, (2) CLI 프레임워크 최소 기능 충족, (3) 공개 API 동결(freeze) 을 목표로 한다.

이 문서는 **살아있는 문서**다. 작업이 진행되면 맨 아래 [진행 현황](#진행-현황-progress) 의 체크박스가 갱신된다.

---

## 1. 설계 정체성 (변경하지 않는 것)

아래는 "버그"가 아니라 의도된 설계다. 리팩터링/수정 시 깨뜨리지 않는다.

- **미들웨어 체인**: `Command.Handler` 가 `next(ctx)` 를 직접 호출해야 자식으로 내려간다. `Run` 은 자식 핸들러 실행을 *보장하지 않는다*.
- **중첩 context**: 서브커맨드마다 context 가 중첩된다 (`frm`, `mode`, `tab`, `xli` 캐리어).
- **strict positioning**: 한 커맨드의 flag/arg 는 부모/자식에 나타날 수 없고, flag 는 반드시 arg 보다 앞에 와야 한다.
- **단일 실행 트리**: `Command` 트리는 한 번 실행되는 것을 전제로 한다 (root 는 보통 프로세스 싱글톤). 동시/재실행은 비지원 — 이건 *문서화*로 해결한다.

---

## 2. 현재 상태 스냅샷 (2026-06-21 기준)

- `go build ./...` : ✅ pass
- `go test ./...` : ✅ pass
- 커버리지: core **60.9%**, arg **38.3%**, flg **41.5%**, lex **89.2%**, `frm`/`mode`/`tab`/`internal/x`/`xmd` **0% 또는 없음**
- `go vet` : `countdown.go:42` unreachable code 1건

분석 방법: 7개 서브시스템 병렬 심층 분석 → 발견 버그 적대적 검증 → 프레임워크 완성도 평가 (26 에이전트).

---

## 3. 다운스트림 호환성 매트릭스 (깨면 안 되는 API)

xli 를 import 하는 12개 모듈에서 실제로 사용 중인 심볼 (2026-10-07, import 별칭까지 따라가며 집계): `lesomnus/{arrakis, flob, clade, tegra-exporter, payday, roster, shale, cr, gantry}`, `Holiday-Robot/{khala, kamino, bosun}`. 변경 시 이 목록을 기준으로 breaking 여부를 판정한다.

| 패키지 | 사용 중인 심볼 |
|---|---|
| `xli` | `Command`, `Commands`, `Next`, `Handler`, `HandlerFunc`, `Chain`, `On`, `OnF`, `OnRun`, `OnRunPass`, `RequireSubcommand` |
| `arg` | `Args`, `String`, `Get`, `MustGet`, `RestStrings`, `Rest`, `Mono`, `MonoParser`, `Handle`, `Handler` |
| `flg` | `Flags`, `Flag`, `String`, `Switch`, `Int`, `Duration`, `Strings`, `Base`, `Get`, `MustGet`, `Visit`, `VisitP`, `Find`, `Handle`, `Handler` |
| `mode` | `Mode`, `Run`, `Pass` |
| `frm` | `From`, `HasSeq` |
| `xlitest` | `Harness`, `Result` |

**전혀 안 쓰던 것 → Phase 4 에서 정리함**: `OnTap`/`OnTapPass`(삭제), `Countdown`(삭제), `Command.Usage`·플래그의 `Usage`·`xli.S`/`xli.D`/`xli.Stringer`(아무도 읽지 않아 삭제), `NormalizeCompletionArgs`·`DefaultHelpTemplate`(비공개), `lex`(→ `internal/lex`), `tab.ZshTab`(→ `internal/comp.Writer`). tab/completion API 의 나머지와 `Command.Root()` 는 그대로다.

### 기본값(default) 의미론 — ✅ 구현됨 (breaking)
> 아래는 확정 계약이며 Phase 3 에서 구현 완료됨. (요약: `Default`=기본값/read-only, `Value`=파싱값/framework-write, `Get`=명시여부, `MustGet`=Value→Default→panic)


현재 `flg.Base.Value *T` 한 필드가 "생성 시 기본값" 과 "파싱된 사용자 값" 두 의미를 겸한다. `Get()` 이 `Value != nil` 로 `ok` 를 판정하므로, 기본값을 지정한 순간 "사용자가 안 줘도 `ok=true`" 가 되어 의미가 어긋난다 (precedence/"명시 여부" 로직이 조용히 틀어짐). 계약이 애초에 불명확했으므로 **breaking 을 허용하고** 역할을 분리한다.

**확정 계약**:
- `Default *T` — flag/arg 의 **기본값. 프레임워크가 절대 쓰지 않는(read-only) 값.** `nil` = 기본값 없음. (프레임워크 사용자가 지정)
- `Value *T` — **파싱된 사용자 값. 프레임워크가 파싱 때만 씀.** `nil`/`count==0` = 사용자가 안 줌.
- `Get` / `VisitP` / `Find` → `ok = (count > 0)`. 안 줬으면 `(zero, false)`; `Default` 는 보지 않는다.
- `MustGet` / `MustFind` → `Value(준 값) → Default → (둘 다 없으면) panic`. ("기본값 있으면 `MustGet`" 모델)
- `Handle` 은 `Value` 에만 쓴다 → 기존 "기본값 변수 덮어쓰기" footgun 자동 해소.
- help 의 기본값 표시는 `flg.Base.Default()` 메서드(현재 dead, 이름이 값 접근자와 혼동됨) 를 **제거**하고 `flg.Info.Default`(문자열) 로 옮긴다.
- `arg` 패키지에도 동일 원리 적용 ✅ (커밋 `b0796fa`): `arg.Base`/`arg.Rest` 에 `Default` 추가, `Value`=파싱값, `MustGet`=Value→Default→panic.

**다운스트림 영향** (교차 확인 완료):
- `port`/`kind` (arrakis, `MustGet`): ✅ 안전 — `MustGet` 이 `Default` 로 폴백.
- `graph` (clade, `Get`) / `config` (tegra, `Find`): ✅ 영향 없음 — 애초에 기본값 없음.
- **`diff` (arrakis `diff.go`)**: ❌ 깨짐 — `Value:&t` 로 스위치 값을 *코드 주입* 후 `VisitP` 로 읽음. 새 계약에선 "코드 주입 ≠ 사용자 입력" 이라 `VisitP` 가 false. → 마이그레이션: 주입 대신 파싱 경유로 바꾸거나 effective-value 접근자 사용.
- 전 다운스트림 `&flg.X{Value: ...}` → `&flg.X{Default: ...}` 기계적 변경 필요.

---

## 4. 확정 버그 목록 (adversarially verified)

| # | 위치 | 심각도 | 내용 | breaking? |
|---|---|---|---|---|
| B1 | `command.go:80` `Root()` | high | 항상 `nil` 반환 (루프가 `p != nil` 까지 돌아 끝에 nil). 다운스트림 미사용 → 순수 수정 | 아니오 |
| B2 | `help.go.tpl:18` | medium | Usage 에서 arg 사이 공백 없음 → `<SRC><DST>` | 아니오 |
| B3 | `lex/token.go:72` `indexes()` | high | all-dash flag (`-`, `--`) 에서 panic → `Name()/Arg()/WithArg()` 깨짐, `command.go:263` 경유 도달 가능 | 아니오 |
| B4 | `lex/token.go:149` `Spread()` | medium | 단일 short flag 에서 앞 dash 가 사라짐 (`-b`→`b`); degenerate flag panic | 아니오 |
| B5 | `arg/rest.go:57` | high | `Rest.Info()` 에 `Handle` 누락 → `RestStrings` 등 Rest 핸들러가 절대 실행 안 됨 (다운스트림 `arg.RestStrings` 영향) | 수정=개선 |
| B6 | `frame.go:148` | high | switch 판정에 `*flg.Switch` 구체 타입 단언 → 커스텀 no-value flag 불가. 인터페이스로 교체(가산적) | 아니오 |
| B7 | `string.go:11` `xli.S` | low | `Stringer` 인터페이스 시그니처 불일치로 `S` 사용 불가. 미사용 → 순수 수정 | 아니오 |
| B8 | `command.go:273` 외 | high | arg-value completion 이 죽어있음 (`TODO_Completion` 아무도 안 채움); short-flag value completion 오작동; 필수 arg 누락 시 flag-value completion 가림 | 아니오(미사용) |
| B9 | `handler.go:74` | low | `OnTap`/`OnTapPass` 가 `mode.Tab` 에 묶여있는데 이름이 "Tap" 오타. 다운스트림 미사용 → 이름 변경 + deprecated alias | 아니오 |
| B10 | `completion.go:32` | low | `NewCmdCompletion` zsh 핸들러가 2단계보다 얕게 mount 되면 nil-deref panic | 아니오 |

거부된(=의도된 설계) 항목: "Run 이 `Command` io/parent 필드를 mutate" (단일 실행 트리 전제이므로 버그 아님 → 문서화로 처리), `NormalizeCompletionArgs` 의 `buff` 인덱싱(계약 문서화로 처리).

---

## 5. 단계별 로드맵

각 단계는 독립적으로 머지 가능하며, 매 단계 후 **다운스트림 4개 레포를 `replace` 로 빌드/테스트**해 회귀를 검증한다.

### Phase 0 — 정확성 안정화 (non-breaking 버그 픽스 + 테스트) ✅ **구현 완료, 다운스트림 검증 중**
순수 버그 픽스와 누락 테스트. 공개 API 시그니처 변경 없음.
- [x] B1 `Root()` 픽스 + 테스트 (`tree_test.go`)
- [x] B2 help Usage 공백 픽스 + help 렌더링 테스트 (`help_test.go`; required `<X>`/optional `[X]`/variadic `[X...]` 검증)
- [x] B7 `xli.S` 시그니처 픽스 + compile-time 어서션 테스트 (`string_test.go`)
- [x] B5 `Rest.Info()` 에 `Handle` 추가 + 테스트 (`arg/rest_test.go`)
- [x] B3/B4 `lex` panic/dash-drop 하드닝 + 테스트 (`lex/token_test.go`)
- [x] B6 switch 판정을 optional `NoValue()` 인터페이스로 교체 (`flg.Switch` 계속 동작, 커스텀 switch 가능) + 테스트 (`flg/switch_test.go`)
- [x] B9 `OnTap`→`OnTab` 이름 변경, `OnTap`/`OnTapPass` 는 deprecated alias 유지 (xli/arg/flg) + 테스트
- [x] `countdown.go:42` unreachable 제거 + until-done/ctx-done 분기 테스트
- [x] frame.prepare 의 입력-도달 panic(`frame.go:248/276`) 을 `ErrNeedArgs` 로 전환 (Run 은 이미 error 반환 → non-breaking) + 테스트 (`frame_prepare_test.go`)
  - 참고: `frame.go:254`(파서가 받은 토큰보다 많이 소비했다고 보고) 는 *커스텀 Parser 구현 계약 위반*이라 panic 유지 (사용자 입력으로 도달 불가).

**결과**: `go build`/`go vet` 클린, 전체 테스트 통과. 커버리지 core 60.9→**64.0%**, arg 38.3→**46.8%**, flg 41.5→**44.7%**, lex 89.2→**89.9%**.

### Phase 1 — 라이브러리 위생 (robustness) ✅ **완료**
사용자 입력으로 도달 가능한 모든 panic 제거, 에러 보고 일관화.
- [x] 에러 sentinel 표준화: flag-after-arg 를 `ErrFlagAfterArg` + `FlagError` 로 (`errors.Is` 가능), "are must be set at the behind" 문법 오류 제거 ([frame.go](frame.go), [errors.go](errors.go)) + 테스트
- [x] dead 코드 제거: `mode.Resolve` 삭제 (+ `slices` import 제거)
- [x] mode 상수 전부 `Mode` 타입으로 통일 (freeze 전 hygiene; 다운스트림 연산자 우선순위 안전 확인)
- [x] `HasSeq` nil 가드 추가 (이름이 체인보다 길 때 panic 방지 — 다운스트림 `frm.HasSeq` 보호)
- [x] `frm`/`mode`/`tab` 테스트 추가 → **각 100% 커버리지**
- [x] 도달 불가 방어 panic(`frame.go:171/196`) 은 lexer 가 4개 토큰만 반환하므로 "사용자 도달 불가 불변식" 으로 주석 명시(변환 안 함 — DoD 충족)

**Phase 1 에서 제외(범위 재조정)**:
- `command.go:192/277` 의 panic 은 completion 엔진(`runCompletion`) 내부 → **Phase 2 에서 재작성과 함께 처리** (지금 단독 변환은 폐기성 작업).
- `arg.IsMany` 는 `arg.Arg` 인터페이스 멤버이고 Phase 3 usage 포맷(variadic 판정)에 쓸 수 있어 **유지** (제거 결정은 Phase 4 freeze).

**결과**: `go build`/`go vet`/`go test -race` 클린, 전체 통과. 다운스트림 재검증 — flob/clade/tegra **build+test PASS**, arrakis build PASS(테스트 실패는 동일한 xli-무관 `arks` 패키지).

### Phase 2 — Completion 마무리 (B8 본체) ✅ **완료**
tab completion 엔진을 실제로 동작하게 고침.
- [x] arg-value completion 을 arg 의 `Info().Handle`(Tab 모드에서 zero value 로 핸들러 발화) 경유로 라우팅 → `arg.OnTab` 핸들러가 실제로 동작. `arg.Info.TODO_Completion` 필드 **제거**.
- [x] short-flag value completion 픽스: `runCompletion` switch 를 `=` 접미사 우선 판정으로 재배열 + short flag 는 `GetByAlias`/`utf8` 로 조회 ([command.go](command.go))
- [x] **shadowing 픽스**: `--flag=`/`-x=` 의 `=` 접미사 판정을 `need_arg` 단축평가보다 앞으로 옮겨, 필수 arg 가 있어도 flag-value completion 이 가려지지 않게 함
- [x] completion 경로 panic 제거: `tab` nil 가드 → no-op, "some completion not considered" 분기 제거 (completion 은 셸을 절대 crash 시키면 안 됨)
- [x] B10: `NewCmdCompletion` 의 nil-deref 제거 — `Parent().Parent()` 대신 `Root()`(Phase 0 픽스) 사용, panic → error
- [x] completion 통합 테스트 추가 (`completion_run_test.go`): 루트/중첩 서브커맨드, flag-name, long/short flag value, arg value, shadowing, 스크립트 생성
- [x] `tab.Tab` 인터페이스 확장: `Group(name) Tab`(category 그룹화) + `Files(pattern)`/`Dirs()`(셸 경로 완성, `_files`/`_files -/`/`_files -g`) 추가, kind-prefixed 와이어 포맷, 서브커맨드/플래그 category 그룹화 (zsh 5.9 실전 검증: 값/그룹/파일/디렉터리 디스패치). 문서 `docs/completion.md`.
- [x] bash/fish 셸 추가 — zsh 와 같은 라인 프로토콜을 셸별 스크립트가 디코드 (`completions/{bash,fish}`), 실제 셸 구동 테스트(`completion_shell_test.go`, 미설치 시 skip)
- [ ] (post-1.0) powershell

**결과**: 이전엔 arg-value/short-flag value completion 이 **완전히 죽어있었음** → 이제 동작. 코어 커버리지 64.0→**82.8%**. `go test -race`/`vet` 클린, 다운스트림 회귀 통과(`TODO_Completion` 제거가 다운스트림에 영향 없음 확인).

### Phase 3 — 프레임워크 기능 충족 (feature parity)
"진짜 CLI 프레임워크" 최소 기능. API 변경을 수반하므로 freeze 전에 끝낸다.
- [x] ~~내장 `--version`/`-v`~~ → **제공하지 않기로 결정** (사용자가 직접 `version` 서브커맨드/플래그 추가; 다운스트림들도 이미 자체 구현)
- [x] 필수 flag 선언 + 검증: `flg.Base.Required` + `flg.Info.Required`, Run 모드에서만 `ErrFlagRequired` 검증(--help/completion 은 면제) + 테스트
- [x] **기본값 의미론 정리** (확정 계약, breaking — 위 [기본값 의미론](#기본값default-의미론--확정-계약-phase-3-에서-구현-breaking-허용) 절 참조): `flg.Base` 에 `Default *T` 추가하고 `Value *T` 는 파싱값 전용으로 의미 변경, `Get`/`VisitP`/`Find`=`count>0`, `MustGet`/`MustFind`=`Value→Default→panic`, `Default()` 메서드 제거 → `flg.Info.Default`/`HasDefault`, help Options 에 `(default: …)`·`(required)` 표시 + 테스트
  - **arrakis 마이그레이션 필요** (런타임 break): `&flg.String{Value:&default_port}` → `&flg.String{Default:&default_port}` (port/kind). `diff.go` 의 `&flg.Switch{Value:&t}` 코드 주입은 새 계약상 "사용자 입력" 으로 안 잡히므로 목적지 변수를 직접 세팅하거나 핸들러 경유로 변경 필요.
- [x] 값 타입 추가: `Float32`/`Float64`/`Duration` (flg + arg) + 테스트 — 순수 additive
- [x] 값 타입 추가(잔여): repeatable/`[]string` — `flg.Multi[T,P]`(스칼라 `Parser[T]` 재사용, occurrence마다 append) + `flg.Strings = Multi[string, StringParser]` alias. `arg.Rest` 대칭형: `Default []T`/`Value []T`(nil=absent), `Get`=len>0, `MustGet`=Value→Default→panic, `Count`=발생 횟수. 핸들러엔 매 occurrence마다 독립 스냅샷(`slices.Clone`) 전달(앨리어싱 방지). Tab 모드 no-op 유지, Tab|Pass는 누적. `flg/multi.go` + `flg/multi_test.go`.
- [x] 템플릿 1회 파싱 캐시 (`defaultHelpTemplate`, `template.Must`) — 매 호출 재파싱 제거
- [x] ~~custom help template 주입 훅~~ → **만들지 않기로 결정** (사용자 결정; 기본 템플릿만 제공)
- [x] `Synop`(long description) 렌더링: `Command.Synop` 을 help 의 `Description:` 섹션으로 출력 + 테스트 (arg/flg 의 Synop 렌더링은 Phase 4 결정)
- [x] usage 자동 포맷 컨벤션 확정: 현행 `<req>`/`[opt]`/`[opt...]` 유지 (사용자 요청 "optional→`[ARG]`" 충족)
- [x] ~~lazy command initialization (이슈 #2)~~ → **not planned**. 측정: 커맨드 210개(각 flag 5개) eager 생성 ≈ 112µs / 253KB / 2.5k allocs — Go 런타임 기동 비용 대비 무시 가능. 실제 병목은 생성자 내부 작업(→ Handler 로 옮기라는 가이드로 해결)이나 의존성 `init()`(lazy 로 해결 불가). 필요해지면 post-1.0 에 additive 하게 `Command.Init func(*Command)` (헤더 eager, body 는 선택 시 1회 채움) 로 추가 가능.
- [x] enum/choice: `flg.Choice`/`arg.Choice` (+`ChoiceParser`). 파서가 `Complete(tab.Tab)` 를 구현하면 Tab 모드에서 후보 자동 제공.
- [x] 상호배타 그룹: `Command.Exclusive [][]string` → `ErrFlagConflict` (Run 모드에서만 검사).
- [x] env-var 바인딩 → flag 단위가 아니라 **선택적 설정 계층 `cfg` 모듈**로 해결 (`github.com/lesomnus/xli/cfg`, 별도 모듈). payday 의 범용 로더를 옮겨와 확장: 기본값(`New` 시점 root 의 값) < 파일 < env < flag, struct 경로 기반 이름, 엄격한 파일 key, `${env:}`/`${file:}`/`$$` 참조(env/flag 값은 그대로), `cfg.Secret`(파일 회전 재확인), `cfg.Bind`, 출처 기록, 모아서 보고하는 에러 + `Validate`, `Reload`/`Watch`, `cfg.File`, 비밀을 가리는 `config`. 결정과 근거는 [cfg/DESIGN.md](cfg/DESIGN.md).
  - [x] 머지 후: `cfg/go.mod` 의 `replace ../` 를 제거하고 머지된 xli 버전(`v0.0.0-20261006051808-dadaa2417a76`)을 require → `cfg/v0.1.0` 태그. xli 와 cfg 를 함께 고칠 때는 `go work` 로 묶는다.
  - [x] cfg 후속 릴리스: `v0.1.1` (이름이 `_dsn` 으로 끝나는 값의 비밀번호도 가림), `v0.1.2` (값이 하나도 없는 블록을 `config` 출력에서 뺌 — 헤더만 찍히면 다시 읽을 때 null 로 지워짐), `v0.1.3` (앞뒤 공백을 지우는 `TrimSpaceDecoder` — cr·gantry·bosun 의 복사본을 대신함, 경로로 비밀을 만드는 `SetFile` — `token_file` 같은 설정용, `File` 의 Validate 에러에 파일 경로, 스스로 디코드하는 블록의 출력에서 메서드용 내장 구조체(`unimplementedexporterconfig: {}`)를 뺌).
  - [x] payday 이전(한 번에): payday#28 (`6bb6d9c`) — `config.For`/`pdcmd.Load` 등을 지우고 `pd new` 템플릿·`internal/apptest` 를 cfg 로. `docs/migrating.md` 에 대응표.
  - [x] 앱 이전: roster#90, shale#121, cr#71, Holiday-Robot/khala#36, Holiday-Robot/kamino#25. 공통으로 `cli.Cmd` 에서 `cfg.New`/`cfg.Load(l, version, …)`/`cfg.NewCmdConfig`, `cmd.Loader` 제거, `version` 은 설정을 읽지 않음. 저장소의 설정 파일과 운영 설정(khala.deploy, kamino.deploy)을 미리 cfg 로 읽어 확인. 그때 바뀐 동작:
    - cr 은 `auth.password`/`auth.token` 을 `cmd.Secret` (`cfg.SecretOf` + 앞뒤 공백 제거 `Decoder`) 으로, `strictAuth` 제거(파일 전체가 엄격).
    - 파일에 아무도 읽지 않는 키가 있으면 에러(지금까지는 무시).
    - 태그 없는 필드는 snake_case(payday 는 소문자), env 의 `010` 은 10(payday 는 8), `config env` 는 필드 순서(payday 는 정렬).
    - `Validate` 에는 모든 명령에 공통인 검사만; serve 전용 필수값은 지금처럼 사용 시점에. 설정이 필요 없는 명령은 `cfg.Load(l, …)` 의 except 로(khala 의 `pki`).
  - [x] 손으로 덮어쓰던 플래그를 `cfg.Bind` 로: roster#93 (37개 — account/ldap/login/scim serve, login doctor `--hydra`, resources `--file`, trail `--in`), shale#125 (`--as`/`--addr`/`--cluster-addr`, serve 의 `--cp`/`--state`, `--demo`, push `--to`). 빈 값(`--x=`)이 값을 지우고 Switch 로 파일의 true 를 끌 수 있게 됨. roster `--key`/`--base`(맵 병합), `--HAL`(`yaml:"-"`), 조건부 기본값(`:389`), `trail prune --to`, shale `--dev` 는 수동 유지.
- [ ] (nice-to-have, post-1.0) repeatable 다른 원소 타입(`Multi[int,...]` 등)은 `flg.Multi` 로 사소하게 추가 가능.

### Phase 4 — API 동결 & 폴리시 → `v1.0` (진행 중)
- [x] (선행) `flg.Flags.WithCategory` 버그 픽스 — `Base.Category` 필드 + setter (이전엔 no-op)
- [x] README 작성 (검증된 quick-start 예제 포함; 현재 2줄 → 본문)
- [x] 공개 API 최종 점검 (mode 상수 타입 통일 ✅, 죽은 export 제거 — `mode.Resolve`✅, 네이밍 일관성). `xmd` 패키지는 **public 유지 결정** (xli↔frm import cycle 차단용 최소 인터페이스 `Command{GetName/GetFlags/GetArgs}`, 유지 비용 낮음). 12개 모듈의 사용처를 집계해 아무도 안 쓰는 것을 정리:
  - 삭제: deprecated `OnTap`/`OnTapPass`(xli·arg·flg), `Countdown`, 아무도 읽지 않던 `Command.Usage`·플래그의 `Usage`와 그것만을 위한 `Stringer`/`S`/`D`.
  - 비공개·internal 로: `NormalizeCompletionArgs`, `DefaultHelpTemplate`(대입해도 효과 없었음), `lex` → `internal/lex`, `tab.ZshTab` → `internal/comp.Writer`(모든 셸 공통 출력이라 이름이 틀렸음).
  - 일관성: `arg.TabHandlerFunc` 도 `flg` 처럼 `error` 를 반환.
  - `arg.IsMany` 는 **유지** — usage 줄이 가변 인자 판정에 쓰고, 사용자 정의 Arg 가 말할 수 있어야 한다.
  - 점검 중 발견한 버그 수정: 플래그·인자 핸들러가 파싱 중(모드 결정 전)에 불려 `flg.OnRun` 등 모드 조건 핸들러가 `Run` 에서 **한 번도 불리지 않았다** → 모드를 파싱 전에 정하고, 경유 명령의 것은 `Run|Pass`, 마지막 명령의 것은 `Run` 을 보게 함.
- [x] **freeze 결정 완료**: `tab.Tab` 확장(`Group`) 적용, custom help template 미제공 결정, `arg` 패키지 기본값 계약 적용 (커밋 `b0796fa`/`5705f9b`)
- [x] help/에러 UX 폴리시 (`feat/cli-ux`):
  - Usage 줄을 strict positioning 과 일치시킴 (`app deploy [options] <TARGET>`, 이전엔 `<TARGET> [options]` 로 잘못 안내), Options 에 `-h,--help` 표시
  - `*UsageError{Cmd}` — 파싱/검증 에러에 커맨드 경로 prefix (`app deploy: ...`), handler 에러와 구분 가능. `RequireSubcommand` → `ErrNeedCmd`
  - did-you-mean (`internal/suggest`, 편집거리 ≤2 또는 prefix)
  - `Command.Hidden` / `flg.*.Hidden` (+ `Commands.Visible()`/`Flags.Visible()`)
  - `WriteMarkdown` / `WriteMan` 문서 생성
  - completion 버그 픽스: 완성된 flag 뒤 공백(`app --bar=x `)에서 flag 이름을 다시 제안하던 문제
- [x] CI (`.github/workflows/ci.yaml`): 두 모듈 각각 `gofmt`/`vet`/`test -race`, go.mod 가 말하는 Go(1.24.1) 로. fish 를 설치해 셸 completion 테스트가 skip 으로 통과하지 않게 하고, cfg 는 require 한 xli 와 옆의 xli(`go work`) 양쪽에 대고 돌린다.
- [x] 의도된 날카로운 모서리 문서화 (단일 실행 트리, 핸들러의 `next()` 호출 책임, strict positioning) — 패키지 godoc(`doc.go`, 마크다운/man 생성기는 `docgen.go` 로), README 의 "By design" 절, 모든 공개 패키지의 패키지 문서와 핵심 API(`Command`·`Run`·핸들러·에러·`Get`/`MustGet`/`Find` 계약) 주석. 파서의 Parse/String 같은 인터페이스 구현 메서드는 인터페이스 문서로 갈음.
  - [x] "생성자는 가볍게, 무거운 작업은 Handler 에서" 가이드 (`docs/commands.md`) — 이슈 #2(lazy command init) 를 not planned 로 닫으며 대체
- [x] **arrakis 마이그레이션 적용** (lesomnus/arrakis#6, 2026-10-07): render·diff·bump·commit·test 의 `Value:`→`Default:`, 그리고 `diff` 는 `--diff` 스위치에 값을 주입하는 대신 뽑아낸 `render()` 를 `with_diff=true` 로 직접 부른다. 7가지 실행에서 출력이 이전과 같고, 옮기기 전의 arrakis 는 새 xli 에서 `"port": flg not set` 으로 panic 하고 `diff` 는 주입한 스위치를 조용히 무시했다.
- [x] 다운스트림 최종 회귀 통과 — 4개가 아니라 xli 를 쓰는 12개 저장소(13개 모듈)를 이 브랜치에 `replace` 로 대고 빌드·vet·테스트 (2026-10-07): arrakis, flob, clade, tegra-exporter(자기 Go 1.26 으로), payday(+apptest, 자기 go.work 로), roster, shale, cr, khala, kamino, gantry, bosun 모두 통과. 예외는 shale `TestDemoProducer` 하나로, 이 환경에 ffmpeg 가 없어 xli 를 바꾸기 전에도 같은 이유로 실패한다(나머지 e2e 는 CI 와 같은 `-timeout 20m` 으로 통과).
- [x] **AI 에이전트가 한 번에 읽는 help** (2026-10-09): `--help-all` 은 그 명령과 아래 모든 명령의 help 를 깊이 우선, help 가 나열하는 순서로 출력한다. 에이전트가 실행하면 `--help`/`-h` 도 그렇게 하되 16 KiB 까지만 — 넘으면 그 명령의 help 와 아래 모든 명령의 지도: 아래가 없는 명령끼리, 그리고 아래 명령 이름이 같은 명령끼리 한 줄에 묶는다(`app {user,team} {get,ls}`). 지도도 안 들어가면 개수만, 어느 쪽이든 `--help-all` 의 크기를 함께 적는다. 에이전트인지는 환경변수로: `AI_AGENT`(agents.md#136 에서 표준화 중, Claude Code·Copilot·OpenCode 가 설정)와 에이전트별 `CLAUDECODE`·`CODEX_CI`/`CODEX_SANDBOX`/`CODEX_THREAD_ID`·`CURSOR_AGENT`·`GEMINI_CLI`. 사람의 Cursor 터미널에도 붙는 `CURSOR_TRACE_ID` 는 뺐고, `XLI_AGENT`(bool)가 이들보다 우선한다. 함께 `Command.Examples` — help 끝의 `Examples:`, 마크다운·man 에도.
  - 상한은 실측으로 정했다. 처음엔 상한 없이 펼쳤더니 roster 루트가 408개 명령·7,188줄(204 KB), shale 이 197개·93 KB 였다. 16 KiB 에서 다운스트림 13개 CLI 중 9개(tegra-exporter·gantry·arrakis·flob·clade·pd·bosun·kamino·kamiadm)는 루트 한 번에 트리 전체(최대 kamiadm 10.6 KB), cr·khala·shale·roster(64~408개)는 루트에서 그 명령의 help 와 지도(cr 1.8 KB·khala 1.6 KB·shale 3.6 KB·roster 5.1 KB, 지도는 7~29줄)로 모든 명령이 한 번에 보인다. 그 아래 최상위 명령은 roster 의 `control` 하나만 빼고 모두 한 번에 들어오고, `control` 아래 26개도 각각 들어온다(최대 9.4 KB).
  - 지도 대신 앱이 `--help-all` 의 출력을 정의하는 훅도 생각했지만 두지 않았다. `--help-all` 은 "전부" 라는 계약이고, 손으로 쓴 요약은 payday 가 생성하는 명령과 어긋나며, roster 의 verb 집합은 리소스마다 다르고(기본 5개, +watch, +update, holder 16개), help 를 바꾸는 훅을 두지 않기로 한 결정(Phase 3)도 있다. 지도는 트리에서 나오니 어긋나지 않는다.
  - 지도가 드러낸 것: shale 에는 `delegation` 이 두 개 있다. 테넌트·클러스터 두 payday 트리를 붙이면서 `delegation` 이 `clusterGroups`·`tenantGroups` 어느 쪽에도 없어 양쪽에 남았고, 두 번째(클러스터 쪽)는 이름으로 닿지 않는다.
  - 이 저장소의 테스트는 `TestMain` 에서 `XLI_AGENT=0` 으로 고정해 누가 돌려도 같다. 다운스트림 회귀(에이전트 환경, `replace`)는 12개 저장소(13개 모듈) 모두 통과. 실패는 모두 환경 탓: shale `TestDemoProducer`(ffmpeg 없음, 전과 같음), khala 와 shale producer·e2e 의 push 테스트(긴 `TMPDIR` 에서 unix 소켓 경로가 108바이트를 넘음 — `TMPDIR=/tmp` 로 통과), payday `authsession` 의 유휴 세션 테스트(병렬 부하에서만 흔들림, 단독으로 통과). help 를 확인하는 다운스트림 테스트(roster `cmd`, shale `cli`, payday apptest `cmd`)는 사람 환경에서도 통과.
- [x] **조용히 버려지던 입력을 에러로** (2027-01-01, 외부 분석에서 재현한 8건):
  - 묶은 short 플래그는 지원한 적이 없는데 `-vq` 는 `-v` 만 켜고 `-p8080 9090` 은 `8080` 을 버렸다 → `ErrFlagCombined`. 아무도 부르지 않던 `lex.Flag.Spread`/`IsStacked` 삭제.
  - optional 인자가 하나라도 있으면 인자 개수 상한이 풀렸다(`app 1 2 3 4`) → 마지막이 variadic 일 때만 무제한, 아니면 `ErrTooManyArgs`. 파서가 받은 것보다 적게 소비해 남은 단어도 같다.
  - `--` 뒤 단어는 `arg.Remains` 가 없으면 버려졌다 → **`--` 는 플래그의 끝**: 뒤의 단어는 그 명령의 위치 인자로 순서대로 채운다(`app -- -5`). 플래그·서브커맨드로 해석하지 않고, 넘치면 `ErrTooManyArgs`. 마지막 인자가 `Remains` 인 명령은 전과 같이 `--` 뒤 전부가 `Remains` 것이다(`exec -- ls` 가 `ls` 를 POD 로 삼지 않게). `Remains` 는 `--` 앞 단어를 받지 않는다.
  - `-` 로 시작하는 플래그 값은 `--port=-1` 로만 쓴다(결정). `--port -1` 은 전과 같이 `ErrNoFlagValue` 이고, 에러가 쓰는 법을 말한다.
  - `arg` 핸들러의 에러가 사라졌다 → `arg.Info.Handle` 이 `error` 를 반환(breaking, 다운스트림은 `Info` 를 쓰지 않음)하고 usage error 로 보고.
  - 첫 프레임의 `Prev()` 가 nil 이 아닌 더미였고 `frm.HasSeq` 가 거기서 panic → nil.
  - 인자 뒤의 `--help`/`-h`/`--help-all` 은 `ErrFlagAfterArg` 였다 → help 는 어디에 써도 읽는다.
  - `help`·`help-all`·alias `h` 를 선언한 플래그는 닿을 수 없었다 → 파싱 때 panic (optional 인자 + 서브커맨드와 같은 프로그램 오류).
  - 남긴 한계: `--` 뒤에 서브커맨드를 쓸 수 없고, `Remains` 가 있는 명령의 다른 인자는 `-` 로 시작할 수 없다 — 그런 값은 플래그로 선언한다. **다운스트림 12개 회귀는 아직 돌리지 않았다.**
- [x] **help 가독성 + 색 + 카테고리 장려** (2027-01-01):
  - help 를 템플릿(`help.go.tpl`)에서 Go 코드(`help.go`)로. 목록의 설명 열은 그 섹션에서 가장 긴 이름에 맞추고(전엔 20칸 고정이라 긴 플래그에서 깨짐), 30자를 넘는 이름은 한 줄을 따로 쓴다. 인자는 Usage 아래에 끼워 넣던 것을 `Arguments:` 섹션으로, 플래그는 `-p, --port int` / `    --name string` 으로 long 이름을 한 열에. 여러 줄 `Synop`·`Brief` 들여쓰기, 카테고리 사이 빈 줄. `Name:` 의 경로는 `app.remote.add` → `app remote add` (Usage·에러와 같게).
  - `ByCategory`(Commands·Flags): 카테고리 없는 것이 **먼저**. 전엔 선언 순서라 카테고리 뒤에 오면 그 카테고리 것으로 읽혔다. completion·문서 생성·`--help-all` 순서도 같이 바뀐다.
  - 색: 터미널에 쓸 때만. 제목 bold, 이름 cyan, 기본값·주석 dim, `(required)` yellow (테마를 따르는 16색). `NO_COLOR` 끔, `FORCE_COLOR`/`CLICOLOR_FORCE` 켬, `TERM=dumb`·AI 에이전트는 끔. 터미널 판정은 표준 라이브러리(`ModeCharDevice`)로 — 의존성 추가 없음. 한계: Windows 는 강제할 때만, 열 맞춤은 글자 수 기준(CJK 폭 미반영).
  - 카테고리 장려: README 에 절, `docs/commands.md` 에 쓰는 법과 이름 짓는 요령, 실행되는 godoc 예제(`ExampleCommands_WithCategory`, `ExampleCommand_PrintHelp`). 유틸리티는 `WithCategory` 그대로 — 바꾼 것은 위의 순서뿐.
  - **help 문자열이 바뀌었다.** help 를 글자 그대로 확인하는 다운스트림 테스트(roster `cmd`, shale `cli`, payday apptest `cmd`)는 고쳐야 할 수 있다 — 회귀는 아직 돌리지 않았다.
- [ ] **`v1.0.0` 태그** (릴리즈 시점은 사용자 결정)

---

## 6. "Stable" 의 정의 (Definition of Done)

1. 사용자 입력으로 도달 가능한 panic 0개 (모두 error 반환).
2. 확정 버그(섹션 4) 전부 해결 + 회귀 테스트.
3. 최소 기능: subcommand/help/version/required·optional/기본값/공통 값타입/완성된 zsh completion.
4. 전 패키지 의미 있는 테스트 커버리지 (특히 0% 패키지 해소).
5. 공개 API 동결 — `TODO_` export·오타·죽은 export 제거.
6. 다운스트림 4개 레포가 수정 없이(또는 문서화된 최소 마이그레이션으로) 빌드/테스트 통과.
7. README + godoc.

---

## 7. 진행 현황 (Progress)

- **2026-06-21**: 코드베이스 분석 완료, 다운스트림 사용 표면 조사 완료, 로드맵 수립.
- **2026-06-21**: **Phase 0 완료.** 확정 버그 B1~B7, B9 + countdown + frame.prepare panic→error 픽스 및 회귀 테스트 작성.
  - `go build`/`go vet`/`go test -race` 모두 클린. 신규 테스트 파일: `tree_test.go`, `help_test.go`, `string_test.go`, `frame_prepare_test.go`, `flg/switch_test.go` + 기존 테스트 확장.
  - **다운스트림 회귀 검증** (로컬 xli `replace` 후 빌드/테스트):
    - arrakis: build ✅ / xli 사용처(`cmd`) OK — 테스트 실패는 xli 미사용 `arks` 패키지의 기존 이슈
    - flob: build ✅ / test ✅
    - clade: build ✅ / test ✅ (`clade/cmd` 포함)
    - tegra-exporter: build ✅ / test ✅
  - → **breaking change 없음** 확인.

- **2026-06-21**: **Phase 1 완료.** 에러 sentinel 표준화(`ErrFlagAfterArg`), `mode.Resolve` 제거 + mode 상수 타입 통일, `HasSeq` nil 가드, `frm`/`mode`/`tab` 테스트(각 100%). 도달 불가 방어 panic 은 불변식 주석으로 명시. `go test -race` 클린, 다운스트림 회귀 통과.

- **2026-06-21**: **Phase 2 완료.** completion 엔진을 동작하게 수정 — arg-value/short-flag value completion 활성화, shadowing 픽스, panic 제거, B10(nil-deref) 픽스, 통합 테스트(`completion_run_test.go`). 코어 커버리지 82.8%. `tab.Tab` 확장은 Phase 4 freeze 로 이관.

- **2026-06-21**: **Phase 3 (대부분) 완료.** float/duration 값 타입, required flag 검증, **기본값 계약(Default/Value 분리, breaking)**, help 폴리시(템플릿 1회 파싱, `Synop`→Description, default/required 표시). `--version` 은 미제공 결정. 잔여: custom help template 주입(Phase 4), repeatable/env/enum(post-1.0).
  - 커밋: `b22eade`(값타입) · `405896f`(required) · `c1f8071`(기본값 계약, breaking) · 그리고 help 폴리시.

- **2026-07-17**: **repeatable `[]string` 완료 + 위생 작업.**
  - **`flg.Multi[T,P]` + `flg.Strings`** (Phase 3 잔여 값타입 소진). `arg.Rest` 대칭 설계, 핸들러 스냅샷(`slices.Clone`)으로 앨리어싱 방지. README·`docs/flags.md` 갱신.
  - **`internal/comp`** 신설: completion 와이어 프로토콜 상수(`TagPrefix`="$$xli_completion_", `Sep`="\x1f", `Tag(shell)`) 단일 출처화 — `completion.go`/`command.go`/`tab/zsh.go`/`xlitest`/테스트의 중복 리터럴 제거(드리프트 방지). 셸 스크립트엔 sync 주석.
  - **`xmd` public 유지 결정** (Phase 4 API 점검 항목).
  - **커버리지 대폭 상승** (DoD 4번): flg 62.0→**97.4%**, arg 52.2→**94.4%** — Find/MustFind/LookupP, handler 콤비네이터(flg·arg), 각 파서 Parse/String/ToString, `arg.Rest` 계약, Tab 모드 분기 등 테스트 추가.
  - 검증: 26-에이전트급 오케스트레이션(understand→codegen→adversarial review). 리뷰가 찾은 확정 결함 2건(핸들러 슬라이스 앨리어싱 medium, Tab|Pass 누적 테스트 공백 low) 수정 + 회귀 가드. `go build`/`vet`/`test ./...` 클린.

### 다음 작업: Phase 4 (API 동결 & 폴리시 → v1.0)
공개 API 최종 점검(죽은 export 제거, `tab.Tab` 확장 결정, custom help template 주입면 결정), 의도된 날카로운 모서리 문서화, README 작성(현재 2줄)·godoc·예제, 다운스트림 최종 회귀 + **arrakis 마이그레이션 적용**, `v1.0.0` 태그.

> 미해결 확정 버그 중 Phase 0 에서 제외한 것: **B8(completion 본체)** → Phase 2, **B10(`NewCmdCompletion` nil-deref)** → Phase 2 와 함께. 기본값 의미론(landmine) → Phase 3.
