package main

import (
	"fmt"
	"net"
	"strings"

	"golang.org/x/net/ipv4"

	log "github.com/sirupsen/logrus"
	flag "github.com/spf13/pflag"
)

const IcmpHeaderLen = 8
const TotalHeaderLen = ipv4.HeaderLen + IcmpHeaderLen

type Hop struct {
	ttl      int
	ip       net.IP
	hostname string
	mtu      int
}

func (h Hop) String() string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "%s", h.ip)
	if h.hostname != "" {
		fmt.Fprintf(&builder, " hostname=%s", h.hostname)
	}

	fmt.Fprintf(&builder, " ttl=%d", h.ttl)

	if h.mtu > 0 {
		fmt.Fprintf(&builder, " mtu=%d", h.mtu)
	}

	return builder.String()
}

func main() {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
		PadLevelText:  true,
	})

	var verbosity int
	flag.CountVarP(&verbosity, "verbosity", "v", "logging verbosity, may be specified more than once")

	var skipTraceroute bool
	flag.BoolVar(&skipTraceroute, "skip-traceroute", false, "skip traceroute")

	var skipPmtud bool
	flag.BoolVar(&skipPmtud, "skip-pmtud", false, "skip PMTU (path MTU discovery)")

	flag.Parse()

	target := flag.Arg(0)
	if target == "" {
		log.Fatalf("Please provide a target.")
	}

	verbosityLevels := map[int]log.Level{
		0: log.InfoLevel,
		1: log.DebugLevel,
		2: log.TraceLevel,
	}
	if verbosity > 2 {
		verbosity = 2
	}

	log.SetLevel(verbosityLevels[verbosity])

	targetIP, err := ResolveIP(target)
	if err != nil {
		log.Fatalf("Resolving %q: %v", target, err)
	}

	ok, err := SimplePing(targetIP)
	if err != nil {
		log.Fatal(err)
	}
	if !ok {
		log.Fatalf("Target %s does not respond to pings", targetIP)
	}

	var hopIPs []net.IP
	if !skipTraceroute {
		hopIPs, err = Traceroute(targetIP)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		hopIPs = append(hopIPs, targetIP)
	}

	var hops []*Hop
	for idx, hopIP := range hopIPs {
		hop := &Hop{
			ttl: idx + 1,
			ip:  hopIP,
		}

		if hop.ip != nil {
			reverseHostnames, err := net.LookupAddr(hop.ip.String())
			if err != nil {
				log.Debugf("Error during reverse DNS for %s: %v", hopIP, err)
			} else if len(reverseHostnames) < 1 {
				log.Debugf("No errors, but no hostnames during reverse DNS for %s", hopIP)
			} else {
				hop.hostname = strings.TrimSuffix(reverseHostnames[0], ".")
			}
		}

		hops = append(hops, hop)
	}

	if !skipPmtud {
		lastMtu := MaxSize
		for _, hop := range hops {
			if hop.ip == nil {
				log.Debugf("Skipping MTU discovery for invalid hop %s", hop)
				continue
			}

			ok, err := SimplePing(hop.ip)
			if err != nil {
				log.Fatal(err)
			}
			if !ok {
				log.Debugf("Hop %s does not respond to pings, skipping MTU discovery...", hop.ip)
				continue
			}

			mtu, err := FindMTUBetween(hop.ip, MinSize, lastMtu+1)
			if err != nil {
				log.Errorf("Error searching MTU to %s: %v", hop.ip, err)
				continue
			}

			hop.mtu = mtu
			lastMtu = mtu
		}
	}

	for _, hop := range hops {
		log.Infof("Hop: %s", hop)
	}
}
