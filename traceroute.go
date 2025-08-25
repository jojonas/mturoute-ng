package main

import (
	"fmt"
	"net"

	log "github.com/sirupsen/logrus"
	"golang.org/x/net/ipv4"
)

const DefaultTTL = 64

func Traceroute(target net.IP) ([]net.IP, error) {
	log.Debug("Starting traceroute...")

	p, err := NewPinger()
	if err != nil {
		return nil, err
	}
	defer p.Close()

	var retval []net.IP

	for ttl := 1; ttl < DefaultTTL; ttl += 1 {
		log.Tracef("Pinging with TTL %d...", ttl)

		ipHeader, _, icmpMessage, err := p.Ping(target, ttl, MinSize)

		if IsTimeoutError(err) {
			log.Tracef("Got timeout, adding invalid hop")

			retval = append(retval, nil)
			continue
		} else if err != nil {
			return nil, fmt.Errorf("probing with TTL %d: %w", ttl, err)
		}

		log.Tracef("Got reply from %s", ipHeader.Src)
		retval = append(retval, ipHeader.Src)

		if icmpMessage.Type == ipv4.ICMPTypeEchoReply {
			log.Tracef("Reply was an echo reply, traceroute done")

			break
		}
	}

	return retval, nil
}
