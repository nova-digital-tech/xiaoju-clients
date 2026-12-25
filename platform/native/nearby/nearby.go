// Package nearby finds services in the local network by mDNS and DNS-SD, with
// what the system offers: Bonjour on macOS and iOS, NsdManager on Android. A
// service is known by its text record alone; nothing here resolves its address.
package nearby

import "io"

// Discovery announces services and finds those of other devices.
//
//mygo:native
type Discovery interface {
	// Advertise announces a service of a kind, such as "_xiaoju._tcp", until it
	// is closed. An entry of text, key and value, takes at most 254 bytes. What goes
	// wrong is not reported: others just do not see the service.
	Advertise(kind string, name string, port int, text map[string]string) io.Closer
	// Browse calls found with the texts of all services of a kind now seen, each time
	// they change, until it is closed; and denied when the user does not let the
	// app use the local network, which only Apple's systems tell.
	Browse(kind string, found func(texts []map[string]string), denied func()) io.Closer
}
