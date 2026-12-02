package gst_test

import (
	"runtime"
	"testing"

	"github.com/go-gst/go-gst/pkg/gst"
)

// chainPads returns a linked, active src/sink pair that has seen stream-start and segment,
// with fn installed as the sink's chain function.
func chainPads(t *testing.T, fn gst.PadChainFunction) (src, sink gst.Pad) {
	t.Helper()
	gst.Init()

	src = gst.NewPad("src", gst.PadSrc)
	sink = gst.NewPad("sink", gst.PadSink)
	sink.SetChainFunction(fn)
	if ret := src.Link(sink); ret != gst.PadLinkOK {
		t.Fatalf("link failed: %v", ret)
	}
	if !src.SetActive(true) || !sink.SetActive(true) {
		t.Fatal("failed to activate pads")
	}
	segment := gst.NewSegment()
	segment.Init(gst.FormatTime)
	if !src.PushEvent(gst.NewEventStreamStart("test")) || !src.PushEvent(gst.NewEventSegment(segment)) {
		t.Fatal("failed to push stream-start and segment")
	}
	return src, sink
}

func filledBuffer(fill uint8) *gst.Buffer {
	buf := gst.NewBufferAllocate(nil, 4, nil)
	buf.Memset(0, fill, 4)
	return buf
}

func readFirstByte(t *testing.T, buf *gst.Buffer) byte {
	t.Helper()
	m, ok := buf.Map(gst.MapRead)
	if !ok {
		t.Fatal("failed to map buffer")
	}
	defer m.Close()
	p := make([]byte, 1)
	if _, err := m.ReadAt(p, 0); err != nil {
		t.Fatal(err)
	}
	return p[0]
}

func TestPadSetChainFunctionOwnsBuffer(t *testing.T) {
	var kept []*gst.Buffer
	var gotPad gst.Pad

	src, sink := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		gotPad = pad
		if parent != nil {
			t.Errorf("expected nil parent for unparented pad, got %v", parent)
		}
		// the callback owns buffer, so it may keep it beyond the call
		kept = append(kept, buffer)
		return gst.FlowOK
	})

	for i := range 3 {
		if ret := src.Push(filledBuffer(uint8(i))); ret != gst.FlowOK {
			t.Fatalf("push %d returned %v", i, ret)
		}
	}

	runtime.GC()
	runtime.GC()

	if len(kept) != 3 {
		t.Fatalf("got %d buffers, want 3", len(kept))
	}
	for i, buf := range kept {
		if !buf.IsWritable() {
			t.Errorf("buffer %d is not writable, so the callback is not its only owner", i)
		}
		if b := readFirstByte(t, buf); b != uint8(i) {
			t.Errorf("buffer %d has byte %d", i, b)
		}
	}
	if gotPad == nil || gotPad.GetName() != sink.GetName() {
		t.Errorf("callback received wrong pad: %v", gotPad)
	}
}

func TestPadSetChainFunctionFlowReturn(t *testing.T) {
	src, _ := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		if readFirstByte(t, buffer) == 0xff {
			return gst.FlowError
		}
		return gst.FlowOK
	})

	if ret := src.Push(filledBuffer(0)); ret != gst.FlowOK {
		t.Fatalf("got %v, want ok", ret)
	}
	if ret := src.Push(filledBuffer(0xff)); ret != gst.FlowError {
		t.Fatalf("got %v, want error", ret)
	}
}

// A chain function that forwards to another pad, as a proxy pad does, and returns
// its own result instead of the downstream one.
func TestPadSetChainFunctionForward(t *testing.T) {
	var received []byte
	out, _ := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		received = append(received, readFirstByte(t, buffer))
		return gst.FlowError
	})

	var downstream []gst.FlowReturn
	src, _ := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		downstream = append(downstream, out.Push(buffer))
		return gst.FlowOK
	})

	for i := range 2 {
		if ret := src.Push(filledBuffer(uint8(i + 1))); ret != gst.FlowOK {
			t.Fatalf("push %d returned %v", i, ret)
		}
	}

	runtime.GC()
	runtime.GC()

	if len(received) != 2 || received[0] != 1 || received[1] != 2 {
		t.Errorf("downstream received %v, want [1 2]", received)
	}
	if len(downstream) != 2 || downstream[0] != gst.FlowError || downstream[1] != gst.FlowError {
		t.Errorf("downstream returned %v, want two errors", downstream)
	}
}

func TestPadSetChainFunctionReplaceAndRemove(t *testing.T) {
	first, second := 0, 0
	src, sink := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		first++
		return gst.FlowOK
	})

	src.Push(filledBuffer(0))

	sink.SetChainFunction(func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		second++
		return gst.FlowOK
	})
	src.Push(filledBuffer(0))

	sink.SetChainFunction(nil)
	if ret := src.Push(filledBuffer(0)); ret != gst.FlowNotSupported {
		t.Errorf("push without a chain function returned %v, want not-supported", ret)
	}

	if first != 1 || second != 1 {
		t.Fatalf("got first=%d second=%d, want 1 and 1", first, second)
	}
}

func TestPadSetChainListFunction(t *testing.T) {
	var kept []*gst.BufferList
	src, sink := chainPads(t, nil)
	sink.SetChainListFunction(func(pad gst.Pad, parent gst.Object, list *gst.BufferList) gst.FlowReturn {
		kept = append(kept, list)
		if list.Length() > 2 {
			return gst.FlowCustomError
		}
		return gst.FlowOK
	})

	list := gst.NewBufferList()
	list.Insert(-1, filledBuffer(1))
	list.Insert(-1, filledBuffer(2))
	if ret := src.PushList(list); ret != gst.FlowOK {
		t.Fatalf("got %v, want ok", ret)
	}

	long := gst.NewBufferList()
	for i := range 3 {
		long.Insert(-1, filledBuffer(uint8(i)))
	}
	if ret := src.PushList(long); ret != gst.FlowCustomError {
		t.Fatalf("got %v, want custom error", ret)
	}

	runtime.GC()
	runtime.GC()

	if len(kept) != 2 {
		t.Fatalf("got %d lists, want 2", len(kept))
	}
	if !gst.UnsafeMiniObjectFromGlibBorrow(gst.UnsafeBufferListToGlibNone(kept[0])).IsWritable() {
		t.Error("list is not writable, so the callback is not its only owner")
	}
	if kept[0].Length() != 2 || readFirstByte(t, kept[0].Get(1)) != 2 {
		t.Error("kept list does not hold the pushed buffers")
	}
}

func TestPadSetChainListFunctionNilRestoresDefault(t *testing.T) {
	var chained []byte
	src, sink := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		chained = append(chained, readFirstByte(t, buffer))
		return gst.FlowOK
	})
	listCalls := 0
	sink.SetChainListFunction(func(pad gst.Pad, parent gst.Object, list *gst.BufferList) gst.FlowReturn {
		listCalls++
		return gst.FlowOK
	})
	sink.SetChainListFunction(nil)

	list := gst.NewBufferList()
	list.Insert(-1, filledBuffer(1))
	list.Insert(-1, filledBuffer(2))
	if ret := src.PushList(list); ret != gst.FlowOK {
		t.Fatalf("got %v, want ok", ret)
	}

	if listCalls != 0 {
		t.Errorf("removed chain list function was called %d times", listCalls)
	}
	if len(chained) != 2 || chained[0] != 1 || chained[1] != 2 {
		t.Errorf("chain function received %v, want [1 2]", chained)
	}
}

func TestPadSetChainListFunctionNilWritableBuffers(t *testing.T) {
	var writable []bool
	src, sink := chainPads(t, func(pad gst.Pad, parent gst.Object, buffer *gst.Buffer) gst.FlowReturn {
		writable = append(writable, buffer.IsWritable())
		if readFirstByte(t, buffer) == 0xff {
			return gst.FlowError
		}
		return gst.FlowOK
	})
	sink.SetChainListFunction(nil)

	list := gst.NewBufferList()
	list.Insert(-1, filledBuffer(1))
	list.Insert(-1, filledBuffer(0xff))
	list.Insert(-1, filledBuffer(3))
	if ret := src.PushList(list); ret != gst.FlowError {
		t.Fatalf("got %v, want error", ret)
	}

	if len(writable) != 2 {
		t.Fatalf("chain function called %d times, want 2 (stop at the error)", len(writable))
	}
	if !writable[0] || !writable[1] {
		t.Errorf("buffers from a writable list are not writable: %v", writable)
	}
}
