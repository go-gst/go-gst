package gst

import (
	"runtime"

	"github.com/go-gst/go-glib/pkg/core/userdata"
)

// #cgo pkg-config: gstreamer-1.0
// #cgo CFLAGS: -Wno-deprecated-declarations
// #include <gst/gst.h>
// extern gboolean _gogst_gst1_PadEventFunction(GstPad*, GstObject*, GstEvent*);
// extern GstFlowReturn _gogst_gst1_PadChainFunction(GstPad*, GstObject*, GstBuffer*);
// extern GstFlowReturn _gogst_gst1_PadChainListFunction(GstPad*, GstObject*, GstBufferList*);
// extern void destroyUserdata(gpointer);
//
// // gst_pad_chain_list_default is static, so read it from a new pad.
// static GstPadChainListFunction _gogst_default_chain_list_function(void) {
//   static gsize fn = 0;
//   if (g_once_init_enter(&fn)) {
//     GstPad *pad = gst_pad_new(NULL, GST_PAD_SINK);
//     gsize f = (gsize) GST_PAD_CHAINLISTFUNC(pad);
//     gst_object_unref(pad);
//     g_once_init_leave(&fn, f);
//   }
//   return (GstPadChainListFunction) fn;
// }
import "C"

// PadEventFunction wraps GstPadEventFunction.
//
// The callback owns event (transfer full): it must either pass it on (e.g. via
// [Pad.EventDefault] or [Pad.PushEvent]) or drop it. Dropped events are
// unreffed by the garbage collector. parent may be nil.
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#GstPadEventFunction
type PadEventFunction func(pad Pad, parent Object, event *Event) bool

// PadChainFunction wraps GstPadChainFunction.
//
// The callback owns buffer (transfer full): it must either pass it on (e.g. via
// [Pad.Push]) or drop it. Dropped buffers are unreffed by the garbage collector.
// parent may be nil.
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#GstPadChainFunction
type PadChainFunction func(pad Pad, parent Object, buffer *Buffer) FlowReturn

// PadChainListFunction wraps GstPadChainListFunction.
//
// The callback owns list (transfer full): it must either pass it on (e.g. via
// [Pad.PushList]) or drop it. Dropped lists are unreffed by the garbage collector.
// parent may be nil.
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#GstPadChainListFunction
type PadChainListFunction func(pad Pad, parent Object, list *BufferList) FlowReturn

type PadExtManual interface {
	// SetEventFunction wraps gst_pad_set_event_function_full
	//
	// Passing nil restores the default handler, gst_pad_event_default.
	//
	// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_event_function_full
	SetEventFunction(PadEventFunction)

	// SetChainFunction wraps gst_pad_set_chain_function_full
	//
	// The pad must be a sink pad. Passing nil removes the chain function, as on a new pad;
	// buffers pushed to it then fail with [FlowNotSupported].
	//
	// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_chain_function_full
	SetChainFunction(PadChainFunction)

	// SetChainListFunction wraps gst_pad_set_chain_list_function_full
	//
	// The pad must be a sink pad. Passing nil restores the default handler, which
	// chains each buffer of the list separately.
	//
	// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_chain_list_function_full
	SetChainListFunction(PadChainListFunction)
}

// SetEventFunction wraps gst_pad_set_event_function_full
//
// Passing nil restores the default handler, gst_pad_event_default.
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_event_function_full
func (pad *PadInstance) SetEventFunction(fn PadEventFunction) {
	var carg0 *C.GstPad             // in, none, converted
	var carg1 C.GstPadEventFunction // callback, scope: notified, closure: carg2, destroy: carg3, nullable
	var carg2 C.gpointer            // implicit
	var carg3 C.GDestroyNotify      // implicit

	carg0 = (*C.GstPad)(UnsafePadToGlibNone(pad))
	if fn != nil {
		carg1 = (*[0]byte)(C._gogst_gst1_PadEventFunction)
		carg2 = C.gpointer(userdata.Register(fn))
		carg3 = (C.GDestroyNotify)((*[0]byte)(C.destroyUserdata))
	} else {
		// restore the handler every pad starts with; a NULL event function
		// makes GStreamer warn and drop every event
		carg1 = (*[0]byte)(C.gst_pad_event_default)
	}

	C.gst_pad_set_event_function_full(carg0, carg1, carg2, carg3)
	runtime.KeepAlive(pad)
	runtime.KeepAlive(fn)
}

// SetChainFunction wraps gst_pad_set_chain_function_full
//
// The pad must be a sink pad. Passing nil removes the chain function, as on a new pad;
// buffers pushed to it then fail with [FlowNotSupported].
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_chain_function_full
func (pad *PadInstance) SetChainFunction(fn PadChainFunction) {
	var carg0 *C.GstPad             // in, none, converted
	var carg1 C.GstPadChainFunction // callback, scope: notified, closure: carg2, destroy: carg3, nullable
	var carg2 C.gpointer            // implicit
	var carg3 C.GDestroyNotify      // implicit

	carg0 = (*C.GstPad)(UnsafePadToGlibNone(pad))
	// GStreamer ignores the call on a src pad, which would leak the registered callback
	if fn != nil && carg0.direction == C.GST_PAD_SINK {
		carg1 = (*[0]byte)(C._gogst_gst1_PadChainFunction)
		carg2 = C.gpointer(userdata.Register(fn))
		carg3 = (C.GDestroyNotify)((*[0]byte)(C.destroyUserdata))
	}

	C.gst_pad_set_chain_function_full(carg0, carg1, carg2, carg3)
	runtime.KeepAlive(pad)
	runtime.KeepAlive(fn)
}

// SetChainListFunction wraps gst_pad_set_chain_list_function_full
//
// The pad must be a sink pad. Passing nil restores the default handler, which
// chains each buffer of the list separately.
//
// see also https://gstreamer.freedesktop.org/documentation/gstreamer/gstpad.html#gst_pad_set_chain_list_function_full
func (pad *PadInstance) SetChainListFunction(fn PadChainListFunction) {
	var carg0 *C.GstPad                 // in, none, converted
	var carg1 C.GstPadChainListFunction // callback, scope: notified, closure: carg2, destroy: carg3, nullable
	var carg2 C.gpointer                // implicit
	var carg3 C.GDestroyNotify          // implicit

	carg0 = (*C.GstPad)(UnsafePadToGlibNone(pad))
	if fn == nil {
		carg1 = C._gogst_default_chain_list_function()
	} else if carg0.direction == C.GST_PAD_SINK {
		// GStreamer ignores the call on a src pad, which would leak the registered callback
		carg1 = (*[0]byte)(C._gogst_gst1_PadChainListFunction)
		carg2 = C.gpointer(userdata.Register(fn))
		carg3 = (C.GDestroyNotify)((*[0]byte)(C.destroyUserdata))
	}

	C.gst_pad_set_chain_list_function_full(carg0, carg1, carg2, carg3)
	runtime.KeepAlive(pad)
	runtime.KeepAlive(fn)
}
