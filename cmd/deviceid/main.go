// Command deviceid prints this machine's licensing identifier — the device_id
// to put in a seatkey license configuration (or hand to an admin for the
// dashboard). It is the CLI face of internal/deviceid; apps import that
// package directly instead of shelling out to this binary.
//
// Usage:
//
//	deviceid            print the hashed device_id (32 hex chars)
//	deviceid -raw       print the raw platform fingerprint (MachineGuid /
//	                    IOPlatformUUID / machine-id) before hashing
package main

import (
	"flag"
	"fmt"

	"uscreen/internal/deviceid"
)

func main() {
	raw := flag.Bool("raw", false, "print the raw platform fingerprint instead of the hashed device_id")
	flag.Parse()

	if *raw {
		fmt.Println(deviceid.Raw())
		return
	}
	fmt.Println(deviceid.Machine())
}
