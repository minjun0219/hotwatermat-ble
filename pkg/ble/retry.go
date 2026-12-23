package ble

import (
	"time"

	"github.com/minjun0219/hotwatermat-ble/pkg/protocol"
)

// 이 파일은 하드웨어 없이 시험할 수 있게 떼어 낸 순서 제어입니다 (retry_test.go).

// scanUntilFound는 scan을 시작하고, scan이 report를 부르거나 timeout이 지나면 stop으로 멈춥니다.
// 찾았으면 true를 반환합니다. scan이 끝난 뒤에 반환하므로 바로 다시 스캔할 수 있습니다.
//
// 스캔을 멈추는 곳은 여기 하나입니다. 발견 콜백 안에서 멈추면 "찾았다"는 신호보다 스캔 종료가
// 먼저 도착할 수 있어, 매트를 찾고도 못 찾은 것으로 처리됩니다.
func scanUntilFound(timeout time.Duration, scan func(report func()) error, stop func() error) (bool, error) {
	found := make(chan struct{}, 1)
	scanDone := make(chan error, 1)
	go func() {
		scanDone <- scan(func() {
			select {
			case found <- struct{}{}:
			default:
			}
		})
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-found:
		stop()
		<-scanDone
		return true, nil
	case <-timer.C:
		stop()
		<-scanDone
	case err := <-scanDone:
		// 스캔이 스스로 끝남 (권한/어댑터 에러 등)
		if err != nil {
			return false, err
		}
	}
	// 시간이 다 된 순간에 찾았을 수도 있음
	select {
	case <-found:
		return true, nil
	default:
		return false, nil
	}
}

// sendUntil은 send로 명령을 보내고 confirm이 반영을 확인할 때까지 최대 maxSendAttempts번 되풀이합니다.
// confirm이 새 STATUS를 돌려주면 다음 전송은 그 STATUS로 패킷을 만듭니다.
func sendUntil(st *protocol.Status, send func(*protocol.Status) error, confirm func(attempt int) (*protocol.Status, bool)) error {
	for attempt := 1; ; attempt++ {
		if err := send(st); err != nil {
			return err
		}
		after, done := confirm(attempt)
		if done || attempt == maxSendAttempts {
			return nil
		}
		if after != nil {
			st = after
		}
	}
}
