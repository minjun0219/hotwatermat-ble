package ble

import (
	"errors"
	"testing"
	"time"

	"github.com/minjun0219/hotwatermat-ble/pkg/protocol"
)

// fakeScanner는 macOS 어댑터처럼 동작합니다. 발견 콜백은 scan과 다른 고루틴에서 오고,
// scan은 stop이 불려야 끝나며, stop은 scan을 깨운 뒤에도 잠시 더 걸립니다.
type fakeScanner struct {
	stopCh    chan struct{}
	stopDelay time.Duration
	stops     int
}

func (f *fakeScanner) scan(after time.Duration, reports int) func(func()) error {
	return func(report func()) error {
		go func() {
			time.Sleep(after)
			for i := 0; i < reports; i++ {
				report()
			}
		}()
		<-f.stopCh
		return nil
	}
}

func (f *fakeScanner) stop() error {
	f.stops++
	f.stopCh <- struct{}{}
	time.Sleep(f.stopDelay)
	return nil
}

func TestScanUntilFoundNeverMissesReportedDevice(t *testing.T) {
	for i := 0; i < 200; i++ {
		f := &fakeScanner{stopCh: make(chan struct{}), stopDelay: 500 * time.Microsecond}
		found, err := scanUntilFound(5*time.Second, f.scan(0, 3), f.stop)
		if err != nil || !found {
			t.Fatalf("run %d: found=%v err=%v, want found", i, found, err)
		}
		if f.stops != 1 {
			t.Fatalf("run %d: stopped %d times, want 1", i, f.stops)
		}
	}
}

func TestScanUntilFoundTimesOut(t *testing.T) {
	f := &fakeScanner{stopCh: make(chan struct{})}
	found, err := scanUntilFound(20*time.Millisecond, f.scan(0, 0), f.stop)
	if err != nil || found {
		t.Fatalf("found=%v err=%v, want not found without error", found, err)
	}
	if f.stops != 1 {
		t.Fatalf("stopped %d times, want 1", f.stops)
	}
}

func TestScanUntilFoundReturnsScanError(t *testing.T) {
	want := errors.New("adapter off")
	stop := func() error { t.Error("stop called for a scan that already ended"); return nil }
	found, err := scanUntilFound(5*time.Second, func(func()) error { return want }, stop)
	if found || !errors.Is(err, want) {
		t.Fatalf("found=%v err=%v, want %v", found, err, want)
	}
}

func TestSendUntilResendsUntilConfirmed(t *testing.T) {
	first, later := &protocol.Status{}, &protocol.Status{PoweredOff: true}
	for _, tc := range []struct {
		name        string
		confirmedAt int // 0이면 끝내 확인되지 않음
		want        int
	}{
		{"first send applied", 1, 1},
		{"applied on resend", 2, 2},
		{"never applied", 0, maxSendAttempts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []*protocol.Status
			err := sendUntil(first, func(st *protocol.Status) error {
				got = append(got, st)
				return nil
			}, func(attempt int) (*protocol.Status, bool) {
				return later, attempt == tc.confirmedAt
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.want {
				t.Fatalf("sent %d times, want %d", len(got), tc.want)
			}
			if got[0] != first || (len(got) > 1 && got[1] != later) {
				t.Fatal("resend must be built from the latest STATUS")
			}
		})
	}
}

func TestSendUntilStopsOnWriteError(t *testing.T) {
	want := errors.New("write failed")
	sent := 0
	err := sendUntil(nil, func(*protocol.Status) error { sent++; return want },
		func(int) (*protocol.Status, bool) { t.Error("confirm called after a failed write"); return nil, false })
	if !errors.Is(err, want) || sent != 1 {
		t.Fatalf("err=%v sent=%d, want %v after 1 send", err, sent, want)
	}
}

func TestCurrentTempsRaw(t *testing.T) {
	if l, r := currentTempsRaw(nil); l != 0 || r != 0 {
		t.Fatalf("no STATUS: got %#x %#x, want 0 0", l, r)
	}
	if l, r := currentTempsRaw(&protocol.Status{LeftCurrentRaw: 0x25, RightCurrentRaw: 0x24}); l != 0x25 || r != 0x24 {
		t.Fatalf("got %#x %#x, want 0x25 0x24", l, r)
	}
}
