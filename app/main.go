package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"net"
)

type header struct { // byte is same as uint8
	id          []byte //16 bits, 1 byte is 8 bit unsigned int (uint8), so it should be 2 bytes
	headerFlags []byte //16 bits, has QR, OPCODE, AA, TC, RD, RA, Z, RCODE
	// headerFlags >> 16
	qdCount []byte //16 bits, number of question entries
	anCount []byte //16 bits, number of answer resource records(RR)
	nsCount []byte //16 bits, number of name server RR
	arCount []byte //16 bits, number of additional entries
}

type question struct {
	qName []byte //sequence of labels:
	// each label = <len:1byte><content:xbytes>, <len> tells how many subsequent bytes are to be read as content
	// google.com => <6><google><3><com><0>. ALWAYS ends with a null byte
	qType  []byte //2 byte code which specifies the type of the query. 1 for "A" record
	qClass []byte //2 byte code which specifies the class of the query. 1 for "INTERNET"
}
type answer struct {
	aName    []byte //size: variable: same as qName for answer
	aType    []byte //size: 2 bytes: same as qType for answer
	aClass   []byte //size: 2 bytes: same as qType for answer
	ttl      []byte //size: 4 bytes: time(in seconds) that the record can be cached before having to be requested again. SOA's have it as 0. also situations when data is ephemeral
	rdLength []byte //size: 2 bytes: length of rData field
	rData    []byte //size: variable: the record. depends of type and class. for "A" type and "INTERNET" class, record is 4 byte ipv4 addr.
}

func isLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func labelize(domainName string) []byte {
	result := make([]byte, 0)
	var buf bytes.Buffer
	// fmt.Printf("Current: %v\n", []byte(domainName))
	for _, ch := range []byte(domainName) {
		if !isLetter(ch) {
			l := buf.Len()
			result = append(result, byte(l))
			result = append(result, buf.Bytes()...)
			buf.Reset()
			// fmt.Printf("Current: %v\n", result)
			continue
		}
		buf.WriteByte(ch)
	}
	//flush leftover bytes
	l := buf.Len()
	result = append(result, byte(l))
	result = append(result, buf.Bytes()...)
	//append null byte at the end
	result = append(result, byte(0))
	// fmt.Printf("Final QNAME: %v\n", result)
	return result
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

func initQuestion() *question {
	return &question{
		qName:  make([]byte, 0),
		qType:  make([]byte, 2),
		qClass: make([]byte, 2),
	}
}

func initAnswer() *answer {
	return &answer{
		aName:    make([]byte, 0),
		aType:    make([]byte, 2),
		aClass:   make([]byte, 2),
		ttl:      make([]byte, 4),
		rdLength: make([]byte, 2),
		rData:    make([]byte, 0),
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
	binary.BigEndian.PutUint16(head.qdCount, 2)
	binary.BigEndian.PutUint16(head.anCount, 2)
	binary.BigEndian.PutUint16(head.nsCount, 0)
	binary.BigEndian.PutUint16(head.arCount, 0)
}

func (q *question) setTestValues() {
	q.qName = append(q.qName, labelize("codecrafters.io")...)
	binary.BigEndian.PutUint16(q.qType, 1)  // 1 for "A" record
	binary.BigEndian.PutUint16(q.qClass, 1) // 1 for "INTERNET"

}

func (a *answer) setTestValues() {
	a.aName = append(a.aName, labelize("codecrafters.io")...)
	binary.BigEndian.PutUint16(a.aType, 1)
	binary.BigEndian.PutUint16(a.aClass, 1)
	binary.BigEndian.PutUint16(a.ttl, 69)
	binary.BigEndian.PutUint16(a.rdLength, 4)
	a.rData = append(a.rData, []byte("8888")...)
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
func (q *question) convertByte() []byte {
	tmp := make([]byte, 0)
	tmp = append(tmp, q.qName...)
	tmp = append(tmp, q.qType...)
	tmp = append(tmp, q.qClass...)
	return tmp
}

func (a *answer) convertByte() []byte {
	tmp := make([]byte, 0)
	tmp = append(tmp, a.aName...)
	tmp = append(tmp, a.aType...)
	tmp = append(tmp, a.aClass...)
	tmp = append(tmp, a.ttl...)
	tmp = append(tmp, a.rdLength...)
	tmp = append(tmp, a.rData...)
	// fmt.Printf("%v\n", tmp)
	return tmp
}

func parseHeader(data []byte) *header {
	return &header{
		id:          data[:2],
		headerFlags: data[2:4],
		qdCount:     data[4:6],
		anCount:     data[6:8],
		nsCount:     data[8:10],
		arCount:     data[10:12],
	}
}

func parseSingleQuestion(data []byte) *question {
	//works if only one question in query packet
	return &question{
		qName:  data[12 : len(data)-4], // first 12 bytes is header, last 4 bytes is qType and qClass
		qType:  data[len(data)-4 : len(data)-2],
		qClass: data[len(data)-2:],
	}
}

func setHeaderResponse(hdr *header, receivedHdr *header) {
	/*
		100: 4
		1111: 15
		10000000: 2^7 = 128
		hF = headerFlags[0]
		(hF>>3)&1111 = OPCODE
		(hF&1) = RD
		OPCODE << 3 = OPCODE000
		OPCODE000 | RD = OPCODE00RD
		OPCODE00RD | 10000000 = 1OPCODE00RD

		incase want to change RCODE,
		headerFlags[1] & 0 = 0 (0: if OPCODE 0)
		headerFlags[1] & 100 = 100 (4: not implemented)

	*/
	// fmt.Printf("received flags[first byte] of header: %v\n", receivedHdr.headerFlags[0])
	opcode := (receivedHdr.headerFlags[0] >> 3) & 15
	// fmt.Printf("OPCODE:%v\n", opcode)
	rd := receivedHdr.headerFlags[0] & 1
	// fmt.Printf("RD:%v\n", rd)
	opcode = opcode << 3
	// fmt.Printf("OPCODE SHIFTED:%v\n", opcode)
	if opcode == 0 {
		hdr.headerFlags[1] = 0
	} else {
		hdr.headerFlags[1] = hdr.headerFlags[1] | 4
	}
	// fmt.Printf("our updated header flags(second byte):%v\n", hdr.headerFlags[1])
	opcodeRD := opcode | rd
	// fmt.Printf("OPCODE + RD:%v\n", opcodeRD)
	opcodeRD = opcodeRD | 128
	// fmt.Printf("OPCODE + RD | 128:%v\n", opcodeRD)
	hdr.headerFlags[0] = opcodeRD
}

func setQuestionResponse(q *question, receivedQuestion *question) {
	q.qName = receivedQuestion.qName
}

func setAnswerResponse(a *answer, receivedQuestion *question) {
	a.aName = receivedQuestion.qName
}

func getQName(data []byte, offset int) []byte {
	for i, b := range data[offset:] {
		if b == 0 {
			fmt.Printf("Current at i:%d offset:%d of value %v\n", i, offset, b)
			return data[offset : offset+i+1]
		}
	}
	return nil
}

func parseQuestions(data []byte) []question {
	// for {
	// 	if (data[idx]>>6)&3 == 3 { //means 11XXXXXX
	// 		fmt.Printf("POINTER DETECTED:%v at index: %d\n", data[idx], idx)
	// 		offset := int(data[idx])&63<<8 | int(data[idx+1]) // data[idx]&63 gives all bits except first two, left shift by 8 to make space for next 8 bits
	// 		//the offset is from the start of message, 0 pointing to ID of header. So we haev to add 12 to it to get it from start of data.
	// 		offset = offset - 12
	// 		qName := getQName(data, offset)
	// 		q := initQuestion()
	// 		q.setTestValues()
	// 		q.qName = qName
	// 		ques = append(ques, *q)
	// 		fmt.Printf("Appended Q:%v\n", q)
	// 		idx = idx + 6 //skip the next byte, and then next four bytes for TYPE and CLASS
	// 		if len(data) <= idx {
	// 			break
	// 		}
	// 	}
	// 	if (data[idx]>>6)&3 == 0 { //means 00XXXXXX
	// 		fmt.Printf("NO PTR DETECTED:%v at index: %d\n", data[idx], idx)
	// 		qName := getQName(data, idx)
	// 		q := initQuestion()
	// 		q.setTestValues()
	// 		q.qName = qName
	// 		ques = append(ques, *q)
	// 		fmt.Printf("Appended Q:%v\n", q)
	// 		idx = idx + len(qName) + 4
	// 		if len(data) <= idx {
	// 			break
	// 		}
	// 	}
	// }
	ques := make([]question, 0)
	idx := 0
	var buf bytes.Buffer
	for {
		if len(data) <= idx {
			fmt.Printf("Current at idx:%d breaking\n", idx)
			break
		}
		if (data[idx]>>6)&3 == 3 { //means 11XXXXXX
			fmt.Printf("POINTER DETECTED:%v at index: %d\n", data[idx], idx)
			offset := int(data[idx])&63<<8 | int(data[idx+1]) // data[idx]&63 gives all bits except first two, left shift by 8 to make space for next 8 bits
			//the offset is from the start of message, 0 pointing to ID of header. So we haev to add 12 to it to get it from start of data.
			offset = offset - 12
			label := getQName(data, offset)
			buf.Write(label)
			fmt.Printf("Current at idx:%d and label: %v\n", idx, label)
			idx = idx + 2 // since the offset is 14 bits and the first two bits were pointer indicator, 16 bits = 2 bytes
		}
		if data[idx] == 0 {
			fmt.Printf("NULL DETECTED:%v at index: %d\n", data, idx)

			qName := append([]byte(nil), buf.Bytes()...)
			buf.Reset()
			if qName[len(qName)-1] == 0 {
				q := initQuestion()
				q.qName = qName
				q.qType = data[idx : idx+2]
				q.qClass = data[idx+2 : idx+4]
				ques = append(ques, *q)
				idx = idx + 5
				continue
			}
			qName = append(qName, data[idx])
			q := initQuestion()
			q.qName = qName
			q.qType = data[idx+1 : idx+3]
			q.qClass = data[idx+3 : idx+5]
			ques = append(ques, *q)
			idx = idx + 5
			continue
		}
		fmt.Printf("NORMAL LABEL:%v at index: %d\n", data[idx], idx)

		label := extractLabel(data, idx)
		buf.Write(label)
		idx = idx + len(label)
	}
	return ques
}

func extractLabel(data []byte, offset int) []byte {
	l := data[offset] + byte(offset)
	return data[offset : l+1]

}

func cookAnswers(questionSlice []question) []answer {
	answerSlice := make([]answer, 0)
	for _, q := range questionSlice {
		a := initAnswer()
		a.setTestValues()
		a.aName = q.qName
		answerSlice = append(answerSlice, *a)
		fmt.Printf("Appended A:%v\n", a)
	}
	return answerSlice
}

func main() {
	// labelize("google.com")
	resolver := flag.String("resolver", "", "upstream resolver")
	flag.Parse()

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

		receivedData := buf[:size]
		receivedHeader := parseHeader(receivedData)
		receivedQuestion := receivedData[12:]
		fmt.Printf("Received %d bytes from %s: %v\n", size, source, receivedData)
		fmt.Printf("Question bytes: %d\n", len(receivedQuestion))
		questionSlice := parseQuestions(receivedQuestion)
		fmt.Printf("Parsed Questions: %d\n", questionSlice)

		if *resolver != "" {
			binary.BigEndian.PutUint16(receivedHeader.qdCount, 1)
			fmt.Println("Resolver:", *resolver)
			resCon, _ := net.Dial("udp", *resolver)
			defer resCon.Close()
			if err != nil {
				fmt.Println("Failed to resolve UDP address:", err)
				return
			}
			fResponse := make([]byte, 0)
			answerBuf := make([]byte, 1024)
			for i := range len(questionSlice) {
				query := receivedHeader.convertByte()

				query = append(query, questionSlice[i].convertByte()...)
				fmt.Println("query to resolver:", query)
				_, err := resCon.Write(query)
				if err != nil {
					fmt.Println("Failed to send query:", err)
					return
				}
				sz, err := resCon.Read(answerBuf)
				if err != nil {
					fmt.Println("Failed to read response from resolver:", err)
					return
				}
				fmt.Println("Initial Response from resolver:", answerBuf[:sz])
				answerBuf = answerBuf[:sz]
				if len(answerBuf) > len(query) {
					answerBuf = answerBuf[len(query):]
				}
				fResponse = append(fResponse, answerBuf...)

				// answerBuf[]

				fmt.Println("Current iteration answer only:", answerBuf)
				answerBuf = make([]byte, 512)
			}
			if len(fResponse) == 12 {
				fmt.Printf("RESPONSE FINAL: %v\n", fResponse[:12])
				_, err = udpConn.WriteToUDP(fResponse[:12], source)
				if err != nil {
					fmt.Println("Failed to send response:", err)
				}
				continue
			}
			hdr := initHeader()
			hdr.setTestValues()
			hdr.id = receivedHeader.id
			setHeaderResponse(hdr, receivedHeader)
			binary.BigEndian.PutUint16(hdr.qdCount, uint16(len(questionSlice)))
			binary.BigEndian.PutUint16(hdr.anCount, uint16(len(questionSlice)))
			response := hdr.convertByte()
			for _, q := range questionSlice {
				response = append(response, q.convertByte()...)
			}
			response = append(response, fResponse...)
			// fmt.Printf("RESPONSE FINAL: %v\n", response)
			_, err = udpConn.WriteToUDP(response, source)
			if err != nil {
				fmt.Println("Failed to send response:", err)
			}
			continue
		}

		// Create an empty response
		hdr := initHeader()
		hdr.setTestValues()
		hdr.id = receivedHeader.id
		setHeaderResponse(hdr, receivedHeader)

		binary.BigEndian.PutUint16(hdr.qdCount, uint16(len(questionSlice)))
		binary.BigEndian.PutUint16(hdr.anCount, uint16(len(questionSlice)))
		answerSlice := cookAnswers(questionSlice)

		response := hdr.convertByte()
		// response = append(response, ques.convertByte()...)
		for _, q := range questionSlice {
			response = append(response, q.convertByte()...)
		}
		for _, a := range answerSlice {
			response = append(response, a.convertByte()...)

		}
		// response = append(response, ans.convertByte()...)
		fmt.Printf("%v\n", response)
		fmt.Printf("RESPONSE FINAL NO RESOLVER: %v\n", response)
		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
