package main

import (
	"fmt"
	"net"
)

func ResolveIP(host string) (net.IP, error) {
	ip := net.ParseIP(host)

	if ip == nil {
		ipaddr, err := net.ResolveIPAddr("ip", host)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", host, err)
		}

		ip = ipaddr.IP
	}

	return ip, nil
}
