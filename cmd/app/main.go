package main

import (
	"fmt"
	"time"

	"kubo_loadtesting/internal/apiloaders"
)

func main() {
	fmt.Println("=== Starting IPFS Load Testing ===")
	start := time.Now()

	// 1️⃣ Load test /api/v0/add (upload files)
	fmt.Println("\n--- /api/v0/add Load Test ---")
	apiloaders.LoadAddAPI()

	// 2️⃣ Load test /api/v0/cat (read files)
	fmt.Println("\n--- /api/v0/cat Load Test ---")
	apiloaders.LoadCatAPI()

	// 3️⃣ Load test /api/v0/pin/add (pin objects locally)
	fmt.Println("\n--- /api/v0/pin/add Load Test ---")
	apiloaders.LoadPinAddAPI()

	// 4️⃣ Load test /api/v0/pin/rm (unpin objects)
	fmt.Println("\n--- /api/v0/pin/rm Load Test ---")
	apiloaders.LoadPinRmAPI()

	// 5️⃣ Load test /api/v0/name/publish (publish IPNS names)
	fmt.Println("\n--- /api/v0/name/publish Load Test ---")
	apiloaders.LoadIPNSPublishAPI()

	// 6️⃣ Load test /api/v0/name/resolve (resolve IPNS names)
	fmt.Println("\n--- /api/v0/name/resolve Load Test ---")
	apiloaders.LoadIPNSResolveAPI()

	elapsed := time.Since(start)
	fmt.Printf("\n=== Finished IPFS Load Testing in %s ===\n", elapsed)
}
