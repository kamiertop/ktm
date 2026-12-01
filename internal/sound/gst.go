package sound

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// These layouts mirror GList, GValue, and the public prefix of GstMessage.
// GStreamer exposes the message type and source as fields via C macros.
type gstList struct {
	data uintptr
	next *gstList
	prev *gstList
}

// The first field of GTypeInstance points to its GObject class.
type gTypeInstance struct {
	class uintptr
}

type gValue struct {
	valueType uintptr
	data      [2]uint64
}

type gstMiniObject struct {
	objectType            uintptr
	refCount, lock, flags uint32
	copy, dispose, free   uintptr
	privateFlags          uint32
	privateData           uintptr
}

type gstMessage struct {
	object    gstMiniObject
	kind      uint32
	timestamp uint64
	source    uintptr
}

const (
	gstStateNull    = 1
	gstStatePaused  = 3
	gstStatePlaying = 4
	gstStateFailure = 0
	gstStateSuccess = 1

	gstMessageEOS          = 1 << 0
	gstMessageError        = 1 << 1
	gstMessageStateChanged = 1 << 6

	gstFormatTime    = 3
	gstSeekFlush     = 1
	gstPlayFlagAudio = "0x2"
	gTypeDouble      = 15 << 2
	gTypeString      = 16 << 2
)

type gstAPI struct {
	initCheck         func(uintptr, uintptr, uintptr) int32
	filenameToURI     func(string, uintptr) *byte
	factoryMake       func(string, uintptr) uintptr
	providerByName    func(string) uintptr
	providerDevices   func(uintptr) *gstList
	hasClasses        func(uintptr, string) int32
	createElement     func(uintptr, uintptr) *gTypeInstance
	displayName       func(uintptr) *byte
	serialize         func(*gValue) *byte
	objectRef         func(uintptr) uintptr
	objectRefSink     func(uintptr) uintptr
	objectUnref       func(uintptr)
	utilSetObjectArg  func(uintptr, string, string)
	elementType       func() uintptr
	setState          func(uintptr, int32) int32
	getState          func(uintptr, *int32, *int32, uint64) int32
	getBus            func(uintptr) uintptr
	busPopFiltered    func(uintptr, uint64, uint32) *gstMessage
	parseStateChanged func(*gstMessage, *int32, *int32, *int32)
	messageUnref      func(*gstMessage)
	queryPosition     func(uintptr, int32, *int64) int32
	seekSimple        func(uintptr, int32, uint32, int64) int32

	free           func(*byte)
	listFree       func(*gstList)
	findProperty   func(uintptr, string) uintptr
	getProperty    func(uintptr, string, *gValue)
	setProperty    func(uintptr, string, *gValue)
	valueInit      func(*gValue, uintptr) *gValue
	valueSetObject func(*gValue, uintptr)
	valueSetString func(*gValue, string)
	valueSetDouble func(*gValue, float64)
	valueGetString func(*gValue) string
	valueUnset     func(*gValue)
}

type gstSymbol struct {
	target any
	name   string
}

var loadGST = sync.OnceValues(func() (*gstAPI, error) {
	api := &gstAPI{}
	libraries := []struct {
		name    string
		symbols []gstSymbol
	}{
		{"glib", []gstSymbol{
			{&api.free, "g_free"},
			{&api.listFree, "g_list_free"},
		}},
		{"gobject", []gstSymbol{
			{&api.findProperty, "g_object_class_find_property"},
			{&api.getProperty, "g_object_get_property"},
			{&api.setProperty, "g_object_set_property"},
			{&api.valueInit, "g_value_init"},
			{&api.valueSetObject, "g_value_set_object"},
			{&api.valueSetString, "g_value_set_string"},
			{&api.valueSetDouble, "g_value_set_double"},
			{&api.valueGetString, "g_value_get_string"},
			{&api.valueUnset, "g_value_unset"},
		}},
		{"gstreamer", []gstSymbol{
			{&api.initCheck, "gst_init_check"},
			{&api.filenameToURI, "gst_filename_to_uri"},
			{&api.factoryMake, "gst_element_factory_make"},
			{&api.providerByName, "gst_device_provider_factory_get_by_name"},
			{&api.providerDevices, "gst_device_provider_get_devices"},
			{&api.hasClasses, "gst_device_has_classes"},
			{&api.createElement, "gst_device_create_element"},
			{&api.displayName, "gst_device_get_display_name"},
			{&api.serialize, "gst_value_serialize"},
			{&api.objectRef, "gst_object_ref"},
			{&api.objectRefSink, "gst_object_ref_sink"},
			{&api.objectUnref, "gst_object_unref"},
			{&api.utilSetObjectArg, "gst_util_set_object_arg"},
			{&api.elementType, "gst_element_get_type"},
			{&api.setState, "gst_element_set_state"},
			{&api.getState, "gst_element_get_state"},
			{&api.getBus, "gst_element_get_bus"},
			{&api.busPopFiltered, "gst_bus_timed_pop_filtered"},
			{&api.parseStateChanged, "gst_message_parse_state_changed"},
			{&api.messageUnref, "gst_message_unref"},
			{&api.queryPosition, "gst_element_query_position"},
			{&api.seekSimple, "gst_element_seek_simple"},
		}},
	}
	for _, library := range libraries {
		handle, err := openLibrary(library.name)
		if err != nil {
			return nil, fmt.Errorf("无法加载 GStreamer 音频运行库: %w", err)
		}
		for _, symbol := range library.symbols {
			address, err := librarySymbol(handle, symbol.name)
			if err != nil {
				return nil, fmt.Errorf("GStreamer 音频接口 %s 不可用: %w", symbol.name, err)
			}
			purego.RegisterFunc(symbol.target, address)
		}
	}
	if api.initCheck(0, 0, 0) == 0 {
		return nil, fmt.Errorf("无法初始化 GStreamer 音频服务")
	}
	return api, nil
})

func nativeString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	base := unsafe.Pointer(ptr)
	length := 0
	for *(*byte)(unsafe.Add(base, length)) != 0 {
		length++
	}
	return string(unsafe.Slice(ptr, length))
}

func (api *gstAPI) ownedString(ptr *byte) string {
	if ptr != nil {
		defer api.free(ptr)
	}
	return nativeString(ptr)
}

func (api *gstAPI) outputDevices(visit func(uintptr) bool) {
	provider := "pulsedeviceprovider"
	switch runtime.GOOS {
	case "windows":
		provider = "wasapi2deviceprovider"
	case "darwin":
		provider = "osxaudiodeviceprovider"
	}
	source := api.providerByName(provider)
	if source == 0 {
		return
	}
	defer api.objectUnref(source)
	devices := api.providerDevices(source)
	defer api.listFree(devices)
	matched := false
	for item := devices; item != nil; item = item.next {
		if !matched && api.hasClasses(item.data, "Audio/Sink") != 0 {
			matched = visit(item.data)
		}
		api.objectUnref(item.data)
	}
}

// The sink's device property identifies an individual output. Provider
// metadata can identify the entire card shared by headphones and speakers.
func (api *gstAPI) outputID(sink *gTypeInstance) string {
	if api.findProperty(sink.class, "device") == 0 {
		return ""
	}
	var value gValue
	api.getProperty(uintptr(unsafe.Pointer(sink)), "device", &value)
	defer api.valueUnset(&value)
	if value.valueType == gTypeString {
		return api.valueGetString(&value)
	}
	return api.ownedString(api.serialize(&value))
}
