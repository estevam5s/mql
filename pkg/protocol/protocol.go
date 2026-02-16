package protocol

import (
	"encoding/binary"
	"fmt"
)

const (
	MessageTypeQuery uint8 = iota
	MessageTypeResponse
	MessageTypeAuth
	MessageTypeError
	MessageTypePing
	MessageTypePong
)

const (
	MagicNumber uint32 = 0x4D514C00
)

type Message struct {
	Magic   uint32
	Type    uint8
	Length  uint32
	Payload []byte
}

func NewMessage(msgType uint8, payload []byte) *Message {
	return &Message{
		Magic:   MagicNumber,
		Type:    msgType,
		Length:  uint32(len(payload)),
		Payload: payload,
	}
}

func (m *Message) Encode() ([]byte, error) {
	buf := make([]byte, 9+m.Length)
	
	binary.BigEndian.PutUint32(buf[0:4], m.Magic)
	buf[4] = m.Type
	binary.BigEndian.PutUint32(buf[5:9], m.Length)
	copy(buf[9:], m.Payload)

	return buf, nil
}

func Decode(data []byte) (*Message, error) {
	if len(data) < 9 {
		return nil, fmt.Errorf("message too short")
	}

	magic := binary.BigEndian.Uint32(data[0:4])
	if magic != MagicNumber {
		return nil, fmt.Errorf("invalid magic number")
	}

	msgType := data[4]
	length := binary.BigEndian.Uint32(data[5:9])

	if len(data) < int(9+length) {
		return nil, fmt.Errorf("incomplete message")
	}

	payload := data[9 : 9+length]

	return &Message{
		Magic:   magic,
		Type:    msgType,
		Length:  length,
		Payload: payload,
	}, nil
}

type QueryMessage struct {
	Database string
	Query    string
}

type ResponseMessage struct {
	Success bool
	Data    string
	Error   string
}
