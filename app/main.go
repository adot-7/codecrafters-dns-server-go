package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

type header struct { // byte is same as uint8
	id          []byte //16 bits, 1 byte is 8 bit unsigned int (uint8), so it should be 2 bytes
	headerFlags []byte //16 bits, has QR, OPCODE, AA, TC, RD, RA, Z, RCODE
	qdCount     []byte //16 bits, number of question entries
	anCount     []byte //16 bits, number of answer resource records(RR)
	nsCount     []byte //16 bits, number of name server RR
	arCount     []byte //16 bits, number of additional entries
}

func initHeader() *header {
	return &header{
		id:          make([]byte, 2),
		headerFlags: make([]byte, 2),
		qdCount:     make([]byte, 2),
		anCount:     make([]byte, 2),
		nsCount:     make([]byte, 2),
		arCount:     make([]byte, 2),
	}
}

func (head *header) setTestValues() {
	// id: 1234
	// flags size: 1|4|1|1|1|1|3|4
	// flags value: QR:1|Opcode:0|AA:0|TC:0|RD:0|RA:0|Z:0|RCODE:0 => 2^15+0...=2^15=
	// qdCount: 0
	// anCount: 0
	// nsCount: 0
	// arCount: 0
	binary.BigEndian.PutUint16(head.id, 1234)
	binary.BigEndian.PutUint16(head.headerFlags, 32768)
	binary.BigEndian.PutUint16(head.qdCount, 0)
	binary.BigEndian.PutUint16(head.anCount, 0)
	binary.BigEndian.PutUint16(head.nsCount, 0)
	binary.BigEndian.PutUint16(head.arCount, 0)
}

func (head *header) convertByte() []byte {
	// make([]byte,x) actually creates a byte slice of prefilled zero values for x elements.
	// doing append on make([]byte,x) will actually append AFTER those x times zero values.
	// FIX is to set the capacity and not value OR just make([]byte, 0) and append. append will take care of reallocating slice size
	tmp := make([]byte, 0)
	tmp = append(tmp, head.id...)
	tmp = append(tmp, head.headerFlags...)
	tmp = append(tmp, head.qdCount...)
	tmp = append(tmp, head.anCount...)
	tmp = append(tmp, head.nsCount...)
	tmp = append(tmp, head.arCount...)
	return tmp
}

func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		receivedData := string(buf[:size])
		fmt.Printf("Received %d bytes from %s: %s\n", size, source, receivedData)

		// Create an empty response
		res := initHeader()
		res.setTestValues()
		fmt.Printf("%v\n", res)
		response := res.convertByte()
		fmt.Printf("%v\n", response)

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
