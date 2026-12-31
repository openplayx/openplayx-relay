package nathole

import (
	"net"
	"testing"

	"github.com/pion/stun/v3"
)

// Discover reads the public address from a real STUN answer.
func TestDiscoverReadsMappedAddress(t *testing.T) {
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := server.ReadFromUDP(buf)
			if err != nil {
				return
			}
			request := &stun.Message{Raw: append([]byte{}, buf[:n]...)}
			if request.Decode() != nil {
				continue
			}
			answer, err := stun.Build(request, stun.BindingSuccess,
				&stun.XORMappedAddress{IP: net.IPv4(203, 0, 113, 7), Port: 4321})
			if err != nil {
				continue
			}
			_, _ = server.WriteToUDP(answer.Raw, from)
		}
	}()
	addresses, _, err := Discover([]string{server.LocalAddr().String()}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(addresses) != 1 || addresses[0] != "203.0.113.7:4321" {
		t.Fatalf("addresses = %v", addresses)
	}
}
