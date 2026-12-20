# Where is my Mooas 3D led clock controller

분실한 무아스 벽시계 리모컨을 대신하는 Go 기반 웹·CLI 리모컨

- 단일 실행 파일에 웹 화면과 송신 명령 11개 내장
- Python 설치나 별도 웹 서버 없이 실행 가능
- 필수 환경은 MQTT 브로커, Zigbee2MQTT, 등록된 IR 송수신기

## 빠른 시작

MQTT 브로커와 Zigbee2MQTT가 실행 중이고 UFO-R11이 등록된 상태에서 프로젝트 루트에서 실행.

```sh
./bin/mooas -logs=
```

브라우저에서 [리모컨 열기](http://127.0.0.1:8766/). 종료는 터미널에서 `Ctrl+C`. 포함된 실행 파일은 macOS Apple Silicon용. 다른 환경은 [직접 빌드](#빌드).

장치 이름이 다르면 `-topic`으로 Zigbee2MQTT의 해당 장치 토픽 지정. `-logs=`는 송신 완료 로그 확인을 끄며, MQTT 전달과 실제 시계 반응을 구분해 확인.

## Product info

[무아스 3D 빅플러스 화이트 벽시계](https://mooas.com/product/detail.html?product_no=240)

무아스 사용설명서 *Mooas 3D LED Wall Clock L* 2쪽과 6쪽 기준

| 항목 | 벽시계 |
| --- | --- |
| 모델명 | `MC-RWLED-L` |
| 크기 (가로 × 깊이 × 높이) | 389 × 23 × 129 mm |
| 무게 | 332 g |
| 전원 | USB 전원, 시간 기억용 CR2032 1개 |

## 필요 구성

- 무아스 3D LED 벽시계 — 적외선 신호 수신
- Mac 또는 서버 — 리모컨 앱, MQTT 브로커, Zigbee2MQTT 실행
- SONOFF Zigbee USB 동글 — Zigbee 네트워크 코디네이터
- Moes UFO-R11 — Zigbee 명령을 적외선으로 송신

## 제어 방식과 확인한 기능

- 송신 장치 — Zigbee2MQTT에 연결한 **Moes UFO-R11**
- [적외선 신호](commands.json) — NEC 주소 `0x00`, 반송파 38 kHz

| 조작 | 실기기에서 확인한 기능 |
| --- | --- |
| 기본 버튼 8개 짧게 | 전원, 화면 전환, 밝기 조절, 12/24시간제 전환, 알람 선택, 스톱워치 조작 |
| MODE 길게 | 시간 설정 진입, 카운트다운 설정 진입, 시간·온도 교대 표시 |
| UP / DOWN 길게 | 카운트다운 값 연속 증가·감소 |
| 온도 화면에서 DOWN 길게 | ℃/℉ 전환 |

## 장치 구성

테스트 환경 기준으로 Mac 한 대에서 Go 리모컨, MQTT 브로커, Zigbee2MQTT를 함께 실행. 기본 리모컨 없이 제어 가능.

```mermaid
flowchart TD
    browser["웹 브라우저"] -->|"HTTP · 기본 포트 8766"| app
    subgraph host["Mac"]
        app["mooas · 웹 서버 또는 CLI"] -->|"MQTT · 기본 포트 1883"| broker["MQTT 브로커 · Aedes"]
        broker -->|"장치 제어 메시지"| z2m["Zigbee2MQTT"]
    end
    z2m -->|"USB"| dongle["SONOFF Zigbee 동글"]
    dongle -->|"Zigbee"| ir["Moes UFO-R11 · IR 송수신기"]
    ir -->|"적외선 · 38 kHz"| clock["무아스 3D LED 벽시계"]
```

IR 송수신기는 시계까지 적외선 경로를 가리지 않는 위치에 배치. CLI 사용 시 브라우저 생략 가능.

### 연결 순서

1. 서버에 USB 동글 연결 후 MQTT 브로커와 Zigbee2MQTT 실행
2. Zigbee2MQTT에서 Moes UFO-R11을 페어링하고 장치 이름을 `IR송수신기`로 지정
3. 리모컨 앱의 기본 토픽 `zigbee2mqtt/IR송수신기/set` 확인. 다른 이름을 사용하면 `-topic`으로 해당 장치의 토픽 지정
4. [웹 리모컨 실행](#웹-리모컨) 후 시간 화면에서 MODE를 짧게 눌러 연도 표시 확인

## 다운로드와 릴리스

[GitHub Releases](https://github.com/cybertramp/where-is-my-mooas-3d-led-clock-controller/releases)에서 운영체제와 CPU에 맞는 압축 파일 선택. Linux, macOS, Windows의 amd64와 arm64 지원. Windows는 `.exe` 실행 파일 사용.

`main` 푸시와 풀 리퀘스트에서 테스트 및 플랫폼별 빌드 실행. `v1.0.0`처럼 `v`로 시작하는 태그를 푸시하면 빌드 성공 후 압축 파일을 GitHub Release에 첨부.

```sh
git tag v1.0.0
git push origin v1.0.0
```

## 빌드 및 실행

### 빌드

Go 1.25 이상, 프로젝트 루트에서 실행

```sh
go test ./...
CGO_ENABLED=0 go build -o ./bin/mooas .
```

### 웹 리모컨

```sh
./bin/mooas -web -ip 127.0.0.1 -port 8767
```

- [웹 리모컨 열기](http://127.0.0.1:8767/) · 종료는 `Ctrl+C`
- 기본 포트 `8766`이 비어 있으면 `./bin/mooas`만으로 실행 가능
- 기존 Python 서버와 함께 실행할 때는 위 예시처럼 `8767` 사용
- 별도 웹 인증 없음. 다른 기기에서 접속할 때는 신뢰할 수 있는 LAN에서만 `-ip`에 Mac의 내부 IP 지정

### CLI

웹 서버 없이 실제 시계에 시간 설정 신호를 한 번 보내고 종료

```sh
./bin/mooas -web=false -command watch_full
```

### 도움말과 버전

```sh
./bin/mooas --help
./bin/mooas --version
```

### 실행 인자

| 인자 | 기본값 | 용도 |
| --- | --- | --- |
| -version | false | 버전 출력 후 종료 |
| -web | true | false이면 -command 필수 |
| -ip | 127.0.0.1 | HTTP 수신 IP |
| -port | 8766 | HTTP 포트 |
| -mqtt | tcp://127.0.0.1:1883 | 브로커 주소 |
| -topic | zigbee2mqtt/IR송수신기/set | IR 장치 토픽 |
| -logs | ../zigbee2mqtt-data/log | 실행 작업 디렉터리 기준 로그 루트. 다른 위치에서 실행하면 절대 경로 지정. `-logs=`로 비활성화 |

## 명령

| 버튼 | 짧게 | 길게 |
| --- | --- | --- |
| 전원 | power | |
| MODE | display | watch_full |
| ALARM | alarm | |
| TIMER | timer | |
| UP | up | long_up |
| DOWN | down | long_down |
| S/S | start_stop | |
| CLEAR | clear | |

### 시간 설정

1. 시간 화면에서 MODE 길게 누르기
2. 시 숫자가 깜빡이면 UP / DOWN으로 값 조절
3. MODE를 짧게 눌러 다음 항목으로 이동

웹에서는 해당 키를 0.7초 이상 누르거나 옆의 ‘길게’ 버튼을 한 번 선택. 긴 누름 신호는 110 ms × 38회로 고정.

## 응답 확인

웹 요청 예시 — `POST /command`에 `{"command":"up"}` 전송. CLI도 동일한 송신 코드 사용.

| 응답 필드 | 값이 `true`일 때의 의미 |
| --- | --- |
| `ok` | MQTT 브로커에 QoS 1로 전달 성공 |
| `monitored` | Zigbee2MQTT 로그 파일 열기 성공 |
| `completed` | Zosung 송신 완료 기록 감지 |

- 송신 완료 확인에는 Zigbee2MQTT의 `zhc:zosung` 디버그 로그 필요
- 로그를 열 수 없으면 MQTT 전달 여부까지만 확인 가능
- 로그를 연 뒤 9초 이내에 완료 기록이 없으면 CLI 종료 코드 `1`
- 완료 로그에 개별 요청 ID가 없어 다른 앱에서 동시에 송신하면 결과가 섞일 수 있음
- 실제 동작 여부는 시계 화면에서 확인

## 구성

- main.go — 실행 인자, HTTP, MQTT, 로그 확인
- web/clock.html — 리모컨 화면과 토스트
- commands.json — 검증된 MQTT 본문. 짧은 누름은 NEC timings 객체, 긴 누름은 Tuya type 0 문자열

`web/clock.html` 또는 `commands.json` 수정 후 재빌드 필요

## License

[MIT License](LICENSE) · Copyright (c) 2026 cybertramp

- Independently developed without reverse engineering the manufacturer's firmware or software.
- IR commands and timing patterns verified by transmitting signals and observing the clock's responses.
- All rights to the Mooas logo belong to Mooas Co., Ltd. The logo is excluded from the MIT License.
