package main

import (
	"encoding/binary"
	"fmt"
	"net"

	log "github.com/sirupsen/logrus"
	"golang.org/x/net/ipv4"
)

const IcmpCodeFragmentationNeeded = 4

const MinSize = TotalHeaderLen
const MaxSize = 10000

func FindMTU(target net.IP) (int, error) {
	return FindMTUBetween(target, MinSize, MaxSize)
}

func FindMTUBetween(target net.IP, lower int, upper int) (int, error) {
	p, err := NewPinger()
	if err != nil {
		return 0, err
	}
	defer p.Close()

	for lower < upper-1 {
		size := (upper + lower) / 2

		log.Tracef("MTU probe: %d (l:%d, u:%d)", size, lower, upper)

		ipHeader, replyPayload, icmpMessage, err := p.Ping(target, DefaultTTL, size)
		if IsTimeoutError(err) || IsMessageTooLongError(err) {
			log.Tracef("Got timeout, adjusting upper limit to %d", size)
			upper = size
			continue

		} else if err != nil {
			return 0, fmt.Errorf("pinging with size %d: %w", size, err)
		}

		switch icmpMessage.Type {
		case ipv4.ICMPTypeEchoReply:
			log.Tracef("Got echo reply, adjusting lower limit to %d", size)
			lower = size

		case ipv4.ICMPTypeDestinationUnreachable:
			if icmpMessage.Code == IcmpCodeFragmentationNeeded {
				nextHopMtu := int(binary.BigEndian.Uint16(replyPayload[6:8]))
				log.Tracef("Got 'destination unreachable' with next hop MTU %d from %s", nextHopMtu, ipHeader.Src)

				if nextHopMtu >= lower && nextHopMtu < upper {
					return nextHopMtu, nil
				}
			}
		}
	}

	log.Tracef("PTMU done: MTU for %s is %d", target, lower)

	return lower, nil
}
