// Command tinymail is a free email relay for a custom domain, built on top of
// Gmail: it accepts inbound mail for your domain and forwards it to a Gmail
// inbox, and relays outbound mail so you can "Send mail as" your own domain.
//
// This is a skeleton entry point — the relay is not implemented yet.
// See README.md for the design and roadmap.
package main

import (
	"fmt"
	"os"
)

const version = "0.0.0-dev"

func main() {
	fmt.Printf("TinyMail %s — free email relay for your custom domain.\n", version)
	fmt.Println("Not implemented yet. See README.md for the design and roadmap.")
	os.Exit(0)
}
