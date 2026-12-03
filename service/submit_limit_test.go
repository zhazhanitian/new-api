package service

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/dto"
)

func TestAcquireSubmitSlotOccupancy(t *testing.T) {
	resetSubmitLimiter()
	settings := dto.ChannelSettings{SubmitLimits: []dto.ChannelSubmitLimit{{
		Model: "jimeng-omnihuman-2.0",
		Mode:  dto.SubmitLimitOccupancy,
		Limit: 1,
	}}}

	held, queued := AcquireSubmitSlot(7, "jimeng-omnihuman-2.0", "task_a", settings)
	if queued || held == nil || !held.Occupancy {
		t.Fatalf("first acquire queued=%v held=%+v", queued, held)
	}
	_, queued = AcquireSubmitSlot(7, "jimeng-omnihuman-2.0", "task_b", settings)
	if !queued {
		t.Fatal("second task should wait")
	}
	again, queued := AcquireSubmitSlot(7, "jimeng-omnihuman-2.0", "task_a", settings)
	if queued || again == nil {
		t.Fatal("same task should keep its slot")
	}
	_, otherChannel := AcquireSubmitSlot(8, "jimeng-omnihuman-2.0", "task_c", settings)
	if otherChannel {
		t.Fatal("another channel has its own slot")
	}
	held.Finish(true, true)
	held, queued = AcquireSubmitSlot(7, "jimeng-omnihuman-2.0", "task_b", settings)
	if queued || held == nil {
		t.Fatal("slot should be free after failure release")
	}
}

func TestAcquireSubmitSlotWindow(t *testing.T) {
	resetSubmitLimiter()
	now := time.Unix(1_700_000_000, 0)
	submitLimitNow = func() time.Time { return now }
	t.Cleanup(func() { submitLimitNow = time.Now })

	settings := dto.ChannelSettings{SubmitLimits: []dto.ChannelSubmitLimit{{
		Model:     "fast-model",
		Mode:      dto.SubmitLimitWindow,
		Limit:     2,
		WindowSec: 1,
	}}}
	first, queued := AcquireSubmitSlot(3, "fast-model", "task_1", settings)
	if queued || first == nil || !first.Window {
		t.Fatalf("first window acquire queued=%v held=%+v", queued, first)
	}
	second, queued := AcquireSubmitSlot(3, "fast-model", "task_2", settings)
	if queued || second == nil {
		t.Fatal("second window slot should pass")
	}
	_, queued = AcquireSubmitSlot(3, "fast-model", "task_3", settings)
	if !queued {
		t.Fatal("third submit should wait")
	}
	first.Finish(false, true)
	_, queued = AcquireSubmitSlot(3, "fast-model", "task_3", settings)
	if queued {
		t.Fatal("unsent window slot should be returned")
	}
}

func TestFindSubmitLimit(t *testing.T) {
	settings := dto.ChannelSettings{SubmitLimits: []dto.ChannelSubmitLimit{
		{Model: "m", Mode: "bad", Limit: 1},
		{Model: "m", Mode: dto.SubmitLimitWindow, Limit: 5},
	}}
	got, ok := settings.FindSubmitLimit("m")
	if !ok || got.Mode != dto.SubmitLimitWindow || got.Limit != 5 || got.WindowSec != 1 || got.WaitMinutes != 60 {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
	if _, ok := settings.FindSubmitLimit("missing"); ok {
		t.Fatal("missing model should submit without a limit")
	}
}
