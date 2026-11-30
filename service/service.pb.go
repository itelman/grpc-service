// Code generated from service.proto by hand.
//
// This sandbox has neither `protoc` nor network access, so the real
// generated file (described in hw7.md) could not be produced by actually
// running protoc. This file is a drop-in functional replacement: the same
// message types, the same field names, and a small hand-rolled protobuf
// wire encoder/decoder (see codec.go) wired into gRPC's codec registry so
// that everything still travels as real length-delimited/varint protobuf
// bytes on the wire.
//
// If you have protoc available, you can replace this file (and
// service_grpc.pb.go) at any time by running the commands from hw7.md:
//
//	protoc --go_out=. --go-grpc_out=. --go-grpc_opt=paths=source_relative \
//	       --go_opt=paths=source_relative *.proto
//
// Nothing else in the project (service.go, acl.go, hub.go, codec.go) needs
// to change if you do: they only use the exported types/functions below.
package service

import "fmt"

type Event struct {
	Timestamp int64
	Consumer  string
	Method    string
	Host      string
}

func (m *Event) Reset() { *m = Event{} }

func (m *Event) String() string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Event{Timestamp:%d Consumer:%q Method:%q Host:%q}",
		m.Timestamp, m.Consumer, m.Method, m.Host)
}

func (m *Event) GetTimestamp() int64 {
	if m != nil {
		return m.Timestamp
	}
	return 0
}

func (m *Event) GetConsumer() string {
	if m != nil {
		return m.Consumer
	}
	return ""
}

func (m *Event) GetMethod() string {
	if m != nil {
		return m.Method
	}
	return ""
}

func (m *Event) GetHost() string {
	if m != nil {
		return m.Host
	}
	return ""
}

// Marshal/Unmarshal implement the wireMessage interface used by the custom
// codec registered in codec.go. Field numbers match service.proto exactly.
func (m *Event) Marshal() ([]byte, error) {
	var buf []byte
	buf = appendVarintField(buf, 1, uint64(m.Timestamp))
	buf = appendStringField(buf, 2, m.Consumer)
	buf = appendStringField(buf, 3, m.Method)
	buf = appendStringField(buf, 4, m.Host)
	return buf, nil
}

func (m *Event) Unmarshal(data []byte) error {
	fields, err := parseFields(data)
	if err != nil {
		return err
	}
	for _, f := range fields {
		switch f.num {
		case 1:
			if f.typ == wireVarint {
				m.Timestamp = int64(f.val)
			}
		case 2:
			if f.typ == wireBytes {
				m.Consumer = string(f.data)
			}
		case 3:
			if f.typ == wireBytes {
				m.Method = string(f.data)
			}
		case 4:
			if f.typ == wireBytes {
				m.Host = string(f.data)
			}
		}
	}
	return nil
}

type Stat struct {
	Timestamp  int64
	ByMethod   map[string]uint64
	ByConsumer map[string]uint64
}

func (m *Stat) Reset() { *m = Stat{} }

func (m *Stat) String() string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Stat{Timestamp:%d ByMethod:%v ByConsumer:%v}",
		m.Timestamp, m.ByMethod, m.ByConsumer)
}

func (m *Stat) GetTimestamp() int64 {
	if m != nil {
		return m.Timestamp
	}
	return 0
}

func (m *Stat) GetByMethod() map[string]uint64 {
	if m != nil {
		return m.ByMethod
	}
	return nil
}

func (m *Stat) GetByConsumer() map[string]uint64 {
	if m != nil {
		return m.ByConsumer
	}
	return nil
}

func (m *Stat) Marshal() ([]byte, error) {
	var buf []byte
	buf = appendVarintField(buf, 1, uint64(m.Timestamp))
	for k, v := range m.ByMethod {
		buf = appendMapEntryField(buf, 2, k, v)
	}
	for k, v := range m.ByConsumer {
		buf = appendMapEntryField(buf, 3, k, v)
	}
	return buf, nil
}

func (m *Stat) Unmarshal(data []byte) error {
	fields, err := parseFields(data)
	if err != nil {
		return err
	}
	for _, f := range fields {
		switch f.num {
		case 1:
			if f.typ == wireVarint {
				m.Timestamp = int64(f.val)
			}
		case 2:
			if f.typ == wireBytes {
				if m.ByMethod == nil {
					m.ByMethod = make(map[string]uint64)
				}
				k, v, err := parseMapEntry(f.data)
				if err != nil {
					return err
				}
				m.ByMethod[k] = v
			}
		case 3:
			if f.typ == wireBytes {
				if m.ByConsumer == nil {
					m.ByConsumer = make(map[string]uint64)
				}
				k, v, err := parseMapEntry(f.data)
				if err != nil {
					return err
				}
				m.ByConsumer[k] = v
			}
		}
	}
	return nil
}

type StatInterval struct {
	IntervalSeconds uint64
}

func (m *StatInterval) Reset() { *m = StatInterval{} }

func (m *StatInterval) String() string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("StatInterval{IntervalSeconds:%d}", m.IntervalSeconds)
}

func (m *StatInterval) GetIntervalSeconds() uint64 {
	if m != nil {
		return m.IntervalSeconds
	}
	return 0
}

func (m *StatInterval) Marshal() ([]byte, error) {
	var buf []byte
	buf = appendVarintField(buf, 1, m.IntervalSeconds)
	return buf, nil
}

func (m *StatInterval) Unmarshal(data []byte) error {
	fields, err := parseFields(data)
	if err != nil {
		return err
	}
	for _, f := range fields {
		if f.num == 1 && f.typ == wireVarint {
			m.IntervalSeconds = f.val
		}
	}
	return nil
}

type Nothing struct {
	Dummy bool
}

func (m *Nothing) Reset() { *m = Nothing{} }

func (m *Nothing) String() string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Nothing{Dummy:%v}", m.Dummy)
}

func (m *Nothing) GetDummy() bool {
	if m != nil {
		return m.Dummy
	}
	return false
}

func (m *Nothing) Marshal() ([]byte, error) {
	var buf []byte
	v := uint64(0)
	if m.Dummy {
		v = 1
	}
	buf = appendVarintField(buf, 1, v)
	return buf, nil
}

func (m *Nothing) Unmarshal(data []byte) error {
	fields, err := parseFields(data)
	if err != nil {
		return err
	}
	for _, f := range fields {
		if f.num == 1 && f.typ == wireVarint {
			m.Dummy = f.val != 0
		}
	}
	return nil
}
