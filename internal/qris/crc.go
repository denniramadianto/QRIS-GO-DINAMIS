// Package qris implements QRIS EMVCo TLV parsing, validation and
// static-to-dynamic conversion. All data is handled locally; this package
// never talks to a payment network.
package qris

import "fmt"

// CRC16 computes CRC16-CCITT (poly 0x1021, init 0xFFFF) over s.
func CRC16(s string) string {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// AppendCRC returns payload + "6304" + CRC16(payload+"6304").
func AppendCRC(payload string) string {
	body := payload + "6304"
	return body + CRC16(body)
}
