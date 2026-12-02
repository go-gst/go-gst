package gst

import (
	"unsafe"

	"github.com/go-gst/go-glib/pkg/core/userdata"
)

// #cgo pkg-config: gstreamer-1.0
// #cgo CFLAGS: -Wno-deprecated-declarations
// #include <gst/gst.h>
import "C"

// GstPadEventFunction has no user_data parameter: the user data given to
// gst_pad_set_event_function_full is stored in the pad itself and read back
// via GST_PAD_EVENTDATA.
//
//export _gogst_gst1_PadEventFunction
func _gogst_gst1_PadEventFunction(carg1 *C.GstPad, carg2 *C.GstObject, carg3 *C.GstEvent) (cret C.gboolean) {
	var fn PadEventFunction
	{
		v := userdata.Load(unsafe.Pointer(carg1.eventdata))
		if v == nil {
			panic(`callback not found`)
		}
		fn = v.(PadEventFunction)
	}

	var pad Pad       // in, none, converted
	var parent Object // in, none, converted, nullable
	var event *Event  // in, full, converted

	pad = UnsafePadFromGlibNone(unsafe.Pointer(carg1))
	if carg2 != nil {
		parent = UnsafeObjectFromGlibNone(unsafe.Pointer(carg2))
	}
	event = UnsafeEventFromGlibFull(unsafe.Pointer(carg3))

	if fn(pad, parent, event) {
		cret = C.TRUE
	}

	return cret
}

// GstPadChainFunction has no user_data parameter: the user data given to
// gst_pad_set_chain_function_full is stored in the pad and read back from chaindata.
//
//export _gogst_gst1_PadChainFunction
func _gogst_gst1_PadChainFunction(carg1 *C.GstPad, carg2 *C.GstObject, carg3 *C.GstBuffer) C.GstFlowReturn {
	var fn PadChainFunction
	{
		v := userdata.Load(unsafe.Pointer(carg1.chaindata))
		if v == nil {
			panic(`callback not found`)
		}
		fn = v.(PadChainFunction)
	}

	var pad Pad        // in, none, converted
	var parent Object  // in, none, converted, nullable
	var buffer *Buffer // in, full, converted

	pad = UnsafePadFromGlibNone(unsafe.Pointer(carg1))
	if carg2 != nil {
		parent = UnsafeObjectFromGlibNone(unsafe.Pointer(carg2))
	}
	buffer = UnsafeBufferFromGlibFull(unsafe.Pointer(carg3))

	return C.GstFlowReturn(fn(pad, parent, buffer))
}

// GstPadChainListFunction has no user_data parameter: the user data given to
// gst_pad_set_chain_list_function_full is stored in the pad and read back from chainlistdata.
//
//export _gogst_gst1_PadChainListFunction
func _gogst_gst1_PadChainListFunction(carg1 *C.GstPad, carg2 *C.GstObject, carg3 *C.GstBufferList) C.GstFlowReturn {
	var fn PadChainListFunction
	{
		v := userdata.Load(unsafe.Pointer(carg1.chainlistdata))
		if v == nil {
			panic(`callback not found`)
		}
		fn = v.(PadChainListFunction)
	}

	var pad Pad          // in, none, converted
	var parent Object    // in, none, converted, nullable
	var list *BufferList // in, full, converted

	pad = UnsafePadFromGlibNone(unsafe.Pointer(carg1))
	if carg2 != nil {
		parent = UnsafeObjectFromGlibNone(unsafe.Pointer(carg2))
	}
	list = UnsafeBufferListFromGlibFull(unsafe.Pointer(carg3))

	return C.GstFlowReturn(fn(pad, parent, list))
}
