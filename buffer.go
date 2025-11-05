package buffer

import (
	"encoding/binary"
	"errors"

	"github.com/grafana/sobek"
	"go.k6.io/k6/js/common"
)

func (m *module) buffer(call sobek.ConstructorCall) *sobek.Object {
	rt := m.vu.Runtime()
	if call.Argument(0) == nil || sobek.IsUndefined(call.Argument(0)) {
		common.Throw(rt, errors.New("argument must not be null or undefined"))
	}
	var size int
	err := rt.ExportTo(call.Argument(0), &size)
	if err != nil {
		common.Throw(rt, err)
	}
	buffer := make([]byte, size)
	offset := 0
	obj := rt.NewObject()
	err = obj.DefineDataProperty("writeInt", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		data := call.Argument(0).Export().(int64)
		binary.BigEndian.PutUint32(buffer, uint32(data))
		offset += 4
		return rt.ToValue(sobek.Undefined())
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)
	err = obj.DefineDataProperty("writeString", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		data := call.Argument(0).Export()
		if data == nil {
			binary.BigEndian.PutUint32(buffer[offset:], 0)
			offset += 4
		} else {
			str := data.(string)
			binary.BigEndian.PutUint32(buffer[offset:], uint32(len(str)))
			offset += 4
			copy(buffer[offset:], str)
			offset += len(str)
		}
		return rt.ToValue(sobek.Undefined())
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)
	err = obj.DefineDataProperty("toArrayBuffer", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		return rt.ToValue(rt.NewArrayBuffer(buffer))
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)

	err = obj.DefineDataProperty("set", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		buffer = call.Argument(0).Export().(sobek.ArrayBuffer).Bytes()
		offset = 0
		return rt.ToValue(sobek.Undefined())
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)

	err = obj.DefineDataProperty("readInt", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		data := binary.BigEndian.Uint32(buffer[offset:])
		offset += 4
		return rt.ToValue(data)
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)
	err = obj.DefineDataProperty("readString", rt.ToValue(func(call sobek.FunctionCall) sobek.Value {
		length := binary.BigEndian.Uint32(buffer[offset:])
		offset += 4
		data := string(buffer[offset : offset+int(length)])
		offset += int(length)
		return rt.ToValue(data)
	}), sobek.FLAG_FALSE, sobek.FLAG_FALSE, sobek.FLAG_TRUE)

	if err != nil {
		common.Throw(rt, err)
	}
	return obj
}
