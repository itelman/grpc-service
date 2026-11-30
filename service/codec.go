// This file gives gRPC a way to put Event/Stat/StatInterval/Nothing on the
// wire without depending on `protoc` having been run in this environment.
//
// It registers a Codec named "proto" - the exact name gRPC-Go falls back to
// when neither the client nor the server picks a content-subtype, which is
// the case for every call in service_test.go. Registering here simply
// overrides the default codec for that name with one that calls the
// Marshal/Unmarshal methods defined on each message type in service.pb.go,
// which implement real protobuf wire format (varints, tags, length-delimited
// strings, maps-as-repeated-entry-messages) by hand. No other part of the
// project needs to know this file exists.
package service

import (
	"encoding/binary"
	"fmt"

	"google.golang.org/grpc/encoding"
)

func init() {
	encoding.RegisterCodec(wireCodec{})
}

// wireMessage is implemented by Event, Stat, StatInterval and Nothing.
type wireMessage interface {
	Marshal() ([]byte, error)
	Unmarshal([]byte) error
}

type wireCodec struct{}

func (wireCodec) Name() string { return "proto" }

func (wireCodec) Marshal(v interface{}) ([]byte, error) {
	m, ok := v.(wireMessage)
	if !ok {
		return nil, fmt.Errorf("wireCodec: %T does not implement wireMessage", v)
	}
	return m.Marshal()
}

func (wireCodec) Unmarshal(data []byte, v interface{}) error {
	m, ok := v.(wireMessage)
	if !ok {
		return fmt.Errorf("wireCodec: %T does not implement wireMessage", v)
	}
	return m.Unmarshal(data)
}

// ---- protobuf wire format primitives ----

const (
	wireVarint  = 0
	wireFixed64 = 1
	wireBytes   = 2
	wireFixed32 = 5
)

func appendVarint(buf []byte, v uint64) []byte {
	for v >= 0x80 {
		buf = append(buf, byte(v)|0x80)
		v >>= 7
	}
	return append(buf, byte(v))
}

func appendTag(buf []byte, fieldNum, wireType int) []byte {
	return appendVarint(buf, uint64(fieldNum)<<3|uint64(wireType))
}

func appendVarintField(buf []byte, fieldNum int, v uint64) []byte {
	buf = appendTag(buf, fieldNum, wireVarint)
	buf = appendVarint(buf, v)
	return buf
}

func appendStringField(buf []byte, fieldNum int, s string) []byte {
	buf = appendTag(buf, fieldNum, wireBytes)
	buf = appendVarint(buf, uint64(len(s)))
	buf = append(buf, s...)
	return buf
}

// appendMapEntryField encodes one key/value pair of a map<string, uint64>
// field as a nested two-field message (key = field 1, value = field 2),
// exactly how real protobuf represents map entries on the wire.
func appendMapEntryField(buf []byte, fieldNum int, key string, value uint64) []byte {
	var entry []byte
	entry = appendStringField(entry, 1, key)
	entry = appendVarintField(entry, 2, value)

	buf = appendTag(buf, fieldNum, wireBytes)
	buf = appendVarint(buf, uint64(len(entry)))
	buf = append(buf, entry...)
	return buf
}

func parseMapEntry(data []byte) (key string, value uint64, err error) {
	fields, err := parseFields(data)
	if err != nil {
		return "", 0, err
	}
	for _, f := range fields {
		switch f.num {
		case 1:
			if f.typ == wireBytes {
				key = string(f.data)
			}
		case 2:
			if f.typ == wireVarint {
				value = f.val
			}
		}
	}
	return key, value, nil
}

type wireField struct {
	num  int
	typ  int
	val  uint64 // populated for wireVarint, wireFixed64, wireFixed32
	data []byte // populated for wireBytes
}

func consumeVarint(data []byte) (v uint64, n int, err error) {
	var shift uint
	for i := 0; i < len(data); i++ {
		b := data[i]
		v |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return v, i + 1, nil
		}
		shift += 7
		if shift >= 64 {
			return 0, 0, fmt.Errorf("protobuf: varint overflow")
		}
	}
	return 0, 0, fmt.Errorf("protobuf: truncated varint")
}

func parseFields(data []byte) ([]wireField, error) {
	var fields []wireField
	i := 0
	for i < len(data) {
		tag, n, err := consumeVarint(data[i:])
		if err != nil {
			return nil, err
		}
		i += n
		fieldNum := int(tag >> 3)
		wireType := int(tag & 0x7)

		switch wireType {
		case wireVarint:
			v, n, err := consumeVarint(data[i:])
			if err != nil {
				return nil, err
			}
			i += n
			fields = append(fields, wireField{num: fieldNum, typ: wireVarint, val: v})

		case wireBytes:
			ln, n, err := consumeVarint(data[i:])
			if err != nil {
				return nil, err
			}
			i += n
			if ln > uint64(len(data)-i) {
				return nil, fmt.Errorf("protobuf: truncated length-delimited field")
			}
			fields = append(fields, wireField{num: fieldNum, typ: wireBytes, data: data[i : i+int(ln)]})
			i += int(ln)

		case wireFixed64:
			if len(data)-i < 8 {
				return nil, fmt.Errorf("protobuf: truncated fixed64")
			}
			v := binary.LittleEndian.Uint64(data[i : i+8])
			fields = append(fields, wireField{num: fieldNum, typ: wireFixed64, val: v})
			i += 8

		case wireFixed32:
			if len(data)-i < 4 {
				return nil, fmt.Errorf("protobuf: truncated fixed32")
			}
			v := binary.LittleEndian.Uint32(data[i : i+4])
			fields = append(fields, wireField{num: fieldNum, typ: wireFixed32, val: uint64(v)})
			i += 4

		default:
			return nil, fmt.Errorf("protobuf: unsupported wire type %d", wireType)
		}
	}
	return fields, nil
}
