# hotwatermat-ble

BLE 온수매트(KDO_HotWaterMat / EQM555)를 커맨드라인으로 제어하는 오픈소스 도구입니다.

WiFi나 클라우드 없이 BLE만으로 직접 제어합니다. 전용 앱 없이 터미널에서 온도 설정, 전원 제어, 상태 확인이 가능합니다.

온수매트 앱의 불편함을 해소하고자 AI를 활용해 블루투스 통신을 리버스 엔지니어링하여, 바이브 코딩으로 CLI를 개발해 AI 에이전트로 제어할 수 있게 만든 프로젝트입니다.

## 아키텍처

```
┌─────────────────────────────────────────────┐
│  CLI (cobra)                                │
│  hotwatermat-ble scan/status/temp/on/off    │
├─────────────────────────────────────────────┤
│  pkg/ble/            BLE 클라이언트          │
│  (tinygo bluetooth, CoreBluetooth on macOS) │
├─────────────────────────────────────────────┤
│  pkg/protocol/       패킷 생성/파싱          │
│  온도 인코딩, 체크섬, 핸드쉐이크, STATUS 파서  │
└─────────────────────────────────────────────┘
```

## 설치

### 릴리즈 다운로드

[Releases](https://github.com/minjun0219/hotwatermat-ble/releases) 페이지에서 플랫폼에 맞는 tar.gz를 다운로드합니다.

```bash
# 예: macOS ARM64 (Apple Silicon)
VERSION=v0.1.0  # 원하는 버전으로 변경
curl -L "https://github.com/minjun0219/hotwatermat-ble/releases/download/${VERSION}/hotwatermat-ble_${VERSION}_darwin_arm64.tar.gz" | tar xzf - hotwatermat-ble
sudo mv hotwatermat-ble /usr/local/bin/
```

### 지원 플랫폼

| OS | 아키텍처 | 파일명 |
|----|---------|--------|
| macOS | amd64 (Intel) | `hotwatermat-ble_VERSION_darwin_amd64.tar.gz` |
| macOS | arm64 (Apple Silicon) | `hotwatermat-ble_VERSION_darwin_arm64.tar.gz` |
| Linux | amd64 | `hotwatermat-ble_VERSION_linux_amd64.tar.gz` |
| Linux | arm64 (Raspberry Pi 등) | `hotwatermat-ble_VERSION_linux_arm64.tar.gz` |

### macOS 설정

릴리즈 바이너리를 macOS에서 실행하려면 추가 설정이 필요합니다.

**1. 개발자 미확인 경고 해제:**

```bash
sudo xattr -d com.apple.quarantine /usr/local/bin/hotwatermat-ble
```

**2. Bluetooth 권한:**

BLE 통신을 위해 터미널에 Bluetooth 접근 권한이 필요합니다:

- 첫 실행 시 macOS가 Bluetooth 권한 팝업을 표시합니다 → **허용**을 선택하세요.
- 팝업이 나타나지 않거나 거부한 경우: 시스템 설정 → 개인정보 보호 및 보안 → Bluetooth → 터미널 앱 허용

**3. 데몬으로 실행할 때:**

launchd가 CLI를 직접 띄우거나, 다른 데몬이 권한 책임을 떼어(disclaim) 자식으로 띄우면 권한은 터미널이 아니라 `hotwatermat-ble` 바이너리 자신에게 붙습니다. 릴리즈 바이너리에는 이를 위한 Info.plist가 들어 있습니다.

- 처음 실행할 때 허락 팝업이 뜹니다. 로그인한 화면에서 **허용**을 선택하세요.
- 릴리즈 바이너리는 매번 같은 인증서로 서명하므로, 한 번 허용하면 업데이트한 뒤에도 유지됩니다. 이 인증서는 프로젝트에서 직접 만든 자체 서명 인증서라 Gatekeeper의 개발자 확인과는 관계없습니다(1번 설정은 그대로 필요합니다).
- root로 도는 launchd 잡은 macOS가 허락을 물을 수 없어 Bluetooth를 쓸 수 없습니다. `UserName`을 지정해 사용자 계정으로 실행하세요.

### 소스 빌드

Go 1.22+ 필요:

```bash
go build -o hotwatermat-ble ./cmd/hotwatermat-ble/
```

macOS에서 데몬으로 띄울 바이너리는 릴리즈와 같은 방식으로 Info.plist를 넣고 서명합니다 (저장소 경로에 공백이 없어야 합니다):

```bash
go build -ldflags "-linkmode external -extldflags '-sectcreate __TEXT __info_plist $PWD/cmd/hotwatermat-ble/Info.plist'" \
  -o hotwatermat-ble ./cmd/hotwatermat-ble/
codesign --force --sign - --identifier io.github.minjun0219.hotwatermat-ble hotwatermat-ble
```

`--sign -`(ad-hoc)으로 서명하면 빌드할 때마다 허락을 한 번 다시 받아야 합니다. 키체인에 코드 서명용 인증서가 있으면 `-` 대신 그 인증서를 넣으세요. 같은 인증서로 서명하는 동안은 다시 빌드해도 허락이 유지됩니다.

## 초기 설정 (setup)

처음 사용할 때 `setup` 명령으로 기기 페어링과 설정을 한 번에 완료할 수 있습니다.

```bash
hotwatermat-ble setup
```

**진행 과정:**

1. **[1/4] 스캔** — 주변 BLE 온수매트를 검색합니다 (5초). 여러 기기가 발견되면 선택합니다.
2. **[2/4] DeviceGid 취득** — 두 가지 방식 중 선택:
   - `[1]` 기존 GID 입력 (공식 앱에서 확인한 12자리 hex)
   - `[2]` 새 페어링 (매트가 페어링 모드일 때)
3. **[3/4] 연결 검증** — 입력한 정보로 실제 연결하여 상태를 확인합니다.
4. **[4/4] 설정 저장** — 플랫폼별 설정 디렉토리에 저장합니다.

설정 완료 후에는 `--address`와 `--device-gid` 없이 명령어를 사용할 수 있습니다.

```bash
# 저장된 설정 초기화
hotwatermat-ble setup --reset
```

## 사용법

### CLI 명령어

```bash
# 기기 스캔
hotwatermat-ble scan

# 현재 상태 확인
hotwatermat-ble status

# 온도 설정 (28.0~45.0°C, 0.5°C 단위)
hotwatermat-ble temp --left 35 --right 35
hotwatermat-ble temp --left 33.5        # 왼쪽만
hotwatermat-ble temp --right 40         # 오른쪽만

# 한쪽만 '운전 대기'로 (반대쪽은 계속 운전, 깨우려면 temp)
hotwatermat-ble standby --right

# 전원 켜기/끄기
hotwatermat-ble on
hotwatermat-ble off
```

### JSON 출력

다른 프로그램이 CLI를 실행해 결과를 읽을 때는 `--json`을 붙입니다. `scan`, `status`, `temp`, `standby`, `on`, `off`에서 쓸 수 있고,
stdout에는 JSON 객체 하나만 출력됩니다. 진행 안내는 그대로 stderr로 나갑니다.

```bash
hotwatermat-ble status --json
# {"power":"on","mode":"HEAT","side":"both","water":"OK","left":{"current":31.5,"target":35},"right":{"current":30,"target":35}}

hotwatermat-ble temp --left 35 --right 35 --verify --json
# {"sent":"temp","left":35,"right":35,"status":{"power":"on", ...}}
```

한쪽이 '운전 대기' 상태면 `status`는 그쪽 현재 온도만 `Right:   25.0°C (standby)`처럼 보여 주고, `--json`에서는 그쪽에 `"standby":true`가 붙습니다.

이때 `target`은 매트에 남아 있는 마지막 설정값입니다.

매트가 에러를 표시하는 중이면(예: 물 부족) `status`는 `Mode:    ERROR`와 `Error:   Er02 (water_low)`만 보여 주고,
`--json`은 `{"power":"on","mode":"ERROR","error":{"code":2,"name":"water_low"}}`처럼 온도 없이 나옵니다. 에러 중에는 온도·수위 칸이
평소 배치가 아니기 때문입니다. 실기기에서 확인한 에러는 물 부족(번호 2)뿐이고, 다른 번호는 `name` 없이 `code`만 나옵니다.
에러 중에 `temp`나 `standby`를 실행하면 아무것도 보내지 않고 `mat_error`로 실패합니다. 물 보충 등 매트에서 에러를 해결한 뒤 다시 실행하세요.

`standby --left` 또는 `standby --right`는 그쪽을 '운전 대기'로 바꾸고, 반대쪽은 계속 운전합니다. 양쪽을 동시에 대기로 둘 수는 없어서, 반대쪽이 이미 대기면 `invalid_argument`로 실패합니다(양쪽을 끄려면 `off`). `temp`로 대기인 쪽의 온도를 정하면 그쪽을 깨워 다시 운전합니다. 지정하지 않은 쪽이 대기면 그대로 둡니다. 결과는 `--verify`로 확인하세요.

`on`과 `off`는 매트 상태로 켜짐·꺼짐을 확인하고, 반영되지 않았으면 최대 3번까지 보냅니다. 끝내 반영되지 않아도 오류로 끝나지는 않으므로, 결과는 `--verify`로 나오는 `power`로 확인하세요.

실패하면 종료 코드는 1이고, stdout에 `{"code":"…","error":"…"}`가 출력됩니다. `code`로 실패 원인을 구분할 수 있습니다.

| code | 의미 |
|------|------|
| `device_not_found` | 매트가 보이지 않음 (공식 앱 연결 중, 범위 밖 등). 잠시 뒤 다시 시도 |
| `error` | 그 밖의 BLE 실패 (연결 끊김, 쓰기 실패, 상태 수신 실패 등) |
| `verify_failed` | 명령은 보냈지만 `--verify`의 상태 확인에 실패 |
| `not_applied` | `temp --verify`, `standby --verify`에서 명령은 보냈지만 매트가 반영하지 않음 (그쪽이 '운전 대기'이거나 목표 온도가 다르거나, 대기가 되지 않음). 앱에서 확인 |
| `bluetooth_unavailable` | 블루투스가 꺼져 있거나 권한이 없음 |
| `auth_failed` | DeviceGid가 이 매트와 맞지 않음 |
| `not_configured` | DeviceGid가 없거나, 매트가 여러 대인데 `--address`가 없음 |
| `mat_error` | 매트가 에러(예: 물 부족)를 표시하는 중이라 `temp`, `standby`를 보내지 않음. 매트에서 해결한 뒤 재시도 |
| `invalid_argument` | 플래그나 값이 잘못됨 (온도 범위 등), 또는 `standby`를 할 수 없는 상태 (전원 꺼짐, 반대쪽이 이미 대기) |

매트는 연결을 하나만 받고 연결 중에는 광고를 멈추므로, 다른 기기가 연결해 있는 경우와 범위 밖인 경우는 구분되지 않고 둘 다
`device_not_found`로 나옵니다.

### 설정 우선순위

기기 주소와 인증 키는 아래 우선순위로 결정됩니다:

1. CLI 플래그 (`--address`, `--device-gid`)
2. 환경변수 (`HOTWATERMAT_ADDRESS`, `HOTWATERMAT_DEVICE_GID`)
3. 설정 파일 (`setup` 명령으로 저장된 값)
4. 자동 스캔 (주소만 — 기기 1개 발견 시 자동 선택)

```bash
# 플래그로 직접 지정
hotwatermat-ble --address <ADDRESS> --device-gid <GID> status

# 환경변수로 설정
export HOTWATERMAT_ADDRESS=12345678-ABCD-EF01-2345-6789ABCDEF01
export HOTWATERMAT_DEVICE_GID=A1B2C3D4E5F6
hotwatermat-ble status

# 디버그 출력
hotwatermat-ble --debug status
```

### 감사 기록

온열기기라서 매트에 닿는 명령(`scan`, `status`, `temp`, `standby`, `on`, `off`, `setup`)은 실행할 때마다 감사 기록을 남깁니다. 끄는
옵션은 없습니다. 기록은 명령마다 두 줄입니다. 매트에 닿기 전에 `attempt`(명령, 지정한 플래그, 버전, 부른 프로세스)를,
끝난 뒤에 `result`(실제로 보낸 값, 결과 `ok` 또는 오류 `code`, 읽었으면 그 뒤 상태)를 남기고, 두 줄은 같은 `req`로
이어집니다. 시그널로 중단되면 결과는 `interrupted`입니다. DeviceGid는 가려서 남깁니다.

macOS에서는 통합 로그(os_log)로 남습니다. 통합 로그는 시스템이 관리하므로 같은 사용자 계정의 프로그램(에이전트 포함)은 root 권한 없이
기록을 지우거나 고칠 수 없고, 줄마다 보낸 프로세스의 경로가 붙습니다. 통합 로그는 일정 기간이 지나면 지워지므로, 오래 보관하려면
root 권한의 별도 수집기로 옮겨 담아야 합니다. 다른 플랫폼에서는 아직 남기지 않습니다.

```bash
# 최근 하루치 감사 기록
log show --style ndjson --predicate 'subsystem == "io.github.minjun0219.hotwatermat-ble"' --last 1d
```

## AI 에이전트

이 저장소에는 AI 에이전트용 [스킬](skills/hotwatermat-ble/SKILL.md)이 들어 있습니다. 스킬은 에이전트에게 CLI 설치와
초기 설정 확인 방법, 명령과 상태 출력을 읽는 법을 알려 줍니다. 지켜야 할 규칙(요청받은 온도만 설정, 명령은 한 번에
하나씩, DeviceGid 노출 금지)과 문제 해결 방법도 담았습니다. Agent Skills 형식을 따르므로 `SKILL.md`를 읽는 에이전트라면
그대로 쓸 수 있습니다.

`setup`은 대화형 명령이어서 스킬은 에이전트가 직접 실행하지 말고 사용자에게 요청하도록 안내합니다. 처음 한 번은 터미널에서
직접 `hotwatermat-ble setup`을 실행해 주세요.

에이전트나 다른 프로그램이 결과를 읽을 때는 [JSON 출력](#json-출력)(`--json`)을 쓰면 됩니다. 실패 원인도 `code`로 구분되어,
다시 시도할지 사용자에게 물을지 판단할 수 있습니다.

[Context7](https://context7.com) 설정 파일(`context7.json`)도 있습니다. Context7에 이 저장소를 등록하면 Context7을 쓰는
에이전트가 문서와 사용 규칙을 함께 받습니다.

## 프로토콜

BLE 프로토콜 전체 사양은 [PROTOCOL.md](PROTOCOL.md)를 참고하세요.

주요 사항:
- BLE 이름: `KDO_HotWaterMat`
- 서비스 UUID: `00001c0d-d102-11e1-9b23-2ce2a80000dd`
- 20바이트 고정 패킷 + 체크섬
- 온도 범위: 28.0~45.0°C, 0.5°C 단위
- 6바이트 DeviceGid 핸드쉐이크 기반 인증 (BLE 본딩 없음)
- BLE 연결은 1개만 가능 (연결 시 매트가 광고 중단)

## 프로젝트 구조

```
hotwatermat-ble/
├── pkg/protocol/          # 패킷 생성/파싱 (순수 Go, BLE 의존성 없음)
├── pkg/ble/               # BLE 클라이언트 (tinygo bluetooth)
├── pkg/config/            # 기기 설정 저장/로드
├── pkg/audit/             # 감사 기록 (macOS 통합 로그)
├── cmd/hotwatermat-ble/   # CLI 바이너리
├── skills/hotwatermat-ble/ # AI 에이전트용 스킬 (Agent Skills 형식)
├── context7.json          # Context7 설정
├── PROTOCOL.md            # BLE 프로토콜 사양서
└── .github/workflows/     # CI/CD (테스트 + 릴리즈)
```

## 개발

```bash
# 프로토콜·감사 기록 테스트
go test -v -race ./pkg/protocol/... ./pkg/audit/...

# CLI 빌드
go build -o hotwatermat-ble ./cmd/hotwatermat-ble/
```

## 라이선스

MIT
