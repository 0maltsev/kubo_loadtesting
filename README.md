# kubo_loadtesting

Документация к Kubo RPC API v0
https://docs.ipfs.tech/reference/kubo/rpc/#getting-started


ВАЖНО! иметь kubo на другом хосте от vegeta

1. Build and run Kubo

Assuming you’ve cloned the Kubo repo from GitHub:

# Clone if you haven’t already
git clone https://github.com/ipfs/kubo.git
cd kubo

# Build
make build

# Install the binary into your PATH (optional)
make install


Now you should have the ipfs binary (either in ./cmd/ipfs/ipfs or in your $GOPATH/bin after make install).

2. Initialize and start your IPFS daemon

Initialize a repo (only the first time):

ipfs init


Start the daemon:

ipfs daemon


By default this exposes the HTTP API at:

127.0.0.1:5001


You can confirm with:

curl http://127.0.0.1:5001/api/v0/version


You should get a JSON response with the version.

3. Prepare your Vegeta load tester

Let’s say you already have the Go code we just fixed (your LoadAddAPI in apiloaders/load_add.go). Create a small main.go to run it:

package main

import "yourmodule/apiloaders"

func main() {
    apiloaders.LoadAddAPI()
}


Replace yourmodule with whatever your Go module path is (go.mod).

4. Run Vegeta load test

Run the Go program:

go run ./...


It will start generating requests like:

POST to http://127.0.0.1:5001/api/v0/add

Uploading random files (so no deduplication)

With the rate/duration/payload size you configured

You should see output like:

Starting attack: 5 RPS for 10s, payload 16384 bytes

--- Summary ---
Requests: 50
Rate: 5.00
Success: 1.00
Throughput (bytes/sec): 81920.00
Latency P50: 20ms  P95: 80ms  P99: 120ms

5. Tips for realistic benchmarking

CPU only: append &only-hash=true to the API URL in your code if you want to measure hashing cost without disk IO.

Disk stress: keep pinning enabled (default) and generate larger payloads (MBs).

Network test: run Vegeta from another machine/container against your Kubo node.