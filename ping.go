package main

import (
	"fmt"
	"net"
	"os"
	"time"

	log "github.com/sirupsen/logrus"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type Pinger struct {
	c   *ipv4.RawConn
	seq int
}

func SimplePing(target net.IP) (bool, error) {
	p, err := NewPinger()
	if err != nil {
		return false, err
	}

	ipHeader, _, icmpMessage, err := p.Ping(target, DefaultTTL, MinSize)
	if IsTimeoutError(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}

	if icmpMessage.Type == ipv4.ICMPTypeEchoReply {
		return true, nil
	}

	return false, fmt.Errorf("got ICMP: %v (from %s)", icmpMessage, ipHeader.Src)
}

func NewPinger() (*Pinger, error) {
	c, err := net.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	r, err := ipv4.NewRawConn(c)
	if err != nil {
		return nil, fmt.Errorf("raw conn: %w", err)
	}

	return &Pinger{
		c: r,
	}, nil
}

func (p *Pinger) Close() error {
	return p.c.Close()
}

func (p *Pinger) Ping(dst net.IP, ttl int, size int) (*ipv4.Header, []byte, *icmp.Message, error) {
	var err error

	if size < MinSize {
		return nil, nil, nil, fmt.Errorf("size must be at least %d bytes (is %d bytes)", MinSize, size)
	}

	pattern := makePattern(size - TotalHeaderLen)

	icmpBody := &icmp.Echo{
		ID:   os.Getpid() & 0xffff,
		Seq:  p.seq,
		Data: pattern,
	}
	icmpMessage := &icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: icmpBody,
	}

	log.Tracef("ICMP id=%04x, seq=%d", icmpBody.ID, icmpBody.Seq)

	p.seq += 1

	icmpBytes, err := icmpMessage.Marshal(nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("marshal ICMP echo request: %w", err)
	}

	ipHeader := &ipv4.Header{
		Version:  ipv4.Version,
		Len:      ipv4.HeaderLen,
		TotalLen: ipv4.HeaderLen + len(icmpBytes),
		Flags:    ipv4.DontFragment,
		TTL:      ttl,
		Protocol: icmpMessage.Type.Protocol(),
		Dst:      dst,
	}

	err = p.c.WriteTo(ipHeader, icmpBytes, nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("WriteTo: %w", err)
	}

	p.c.SetReadDeadline(time.Now().Add(1 * time.Second))

	buffer := make([]byte, 4096)
	ipReplyHeader, replyPayload, _, err := p.c.ReadFrom(buffer)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ReadFrom: %w", err)
	}

	icmpReplyMessage, err := icmp.ParseMessage(ipReplyHeader.Protocol, replyPayload)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("parse reply: %w", err)
	}

	return ipReplyHeader, replyPayload, icmpReplyMessage, nil
}

func makePattern(size int) []byte {
	buffer := make([]byte, size)
	for i := 0; i < size; i++ {
		buffer[i] = (byte)(i & 0xFF)
	}
	return buffer
}
