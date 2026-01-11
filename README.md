# Mini-Scan

Hello!

As you've heard by now, Censys scans the internet at an incredible scale. Processing the results necessitates scaling horizontally across thousands of machines. One key aspect of our architecture is the use of distributed queues to pass data between machines.

---

The `docker-compose.yml` file sets up a toy example of a scanner. It spins up a Google Pub/Sub emulator, creates a topic and subscription, and publishes scan results to the topic. It can be run via `docker compose up`.

Your job is to build the data processing side. It should:

1. Pull scan results from the subscription `scan-sub`.
2. Maintain an up-to-date record of each unique `(ip, port, service)`. This should contain when the service was last scanned and a string containing the service's response.

> **_NOTE_**
> The scanner can publish data in two formats, shown below. In both of the following examples, the service response should be stored as: `"hello world"`.
>
> ```javascript
> {
>   // ...
>   "data_version": 1,
>   "data": {
>     "response_bytes_utf8": "aGVsbG8gd29ybGQ="
>   }
> }
>
> {
>   // ...
>   "data_version": 2,
>   "data": {
>     "response_str": "hello world"
>   }
> }
> ```

Your processing application should be able to be scaled horizontally, but this isn't something you need to actually do. The processing application should use `at-least-once` semantics where ever applicable.

You may write this in any languages you choose, but Go would be preferred.

You may use any data store of your choosing, with `sqlite` being one example. Like our own code, we expect the code structure to make it easy to switch data stores.

Please note that Google Pub/Sub is best effort ordering and we want to keep the latest scan. While the example scanner does not publish scans at a rate where this would be an issue, we expect the application to be able to handle extreme out of orderness. Consider what would happen if the application received a scan that is 24 hours old.

cmd/scanner/main.go should not be modified

---

## Solution

This implementation adds a processor service that consumes scan results from the `scan-sub` subscription and stores them in a SQLite database.

### Architecture

The solution consists of:

- **Processor** (`cmd/processor/main.go`): Consumes messages from Pub/Sub, parses scan data, and stores results
- **Storage Layer** (`pkg/storage/`): Abstract storage interface with SQLite implementation
  - Interface-based design allows easy swapping of storage backends
  - SQLite implementation handles upserts with timestamp-based conflict resolution
- **Scanning Package** (`pkg/scanning/`): Type definitions and helper functions for parsing scan data

### Key Features

1. **Out-of-order handling**: The SQLite upsert uses timestamp comparison to only update records when a newer scan is received, handling messages that arrive out of order (e.g., 24 hours old scans)

2. **Data format support**: Handles both V1 (base64-encoded bytes) and V2 (plain string) data formats

3. **At-least-once semantics**: Messages are ACK'd only after successful processing, otherwise NACK'd for retry

4. **Horizontal scalability**: The storage interface abstraction and stateless processor design allow for horizontal scaling (multiple processor instances can consume from the same subscription)

### Testing

#### Manual Testing

1. Start the services:
   ```bash
   docker compose up --build
   ```

2. Wait for the processor to start consuming messages (check logs)

3. Query the database to verify scans are being stored:
   ```bash
   docker compose exec processor sqlite3 /data/scan_results.db "SELECT ip, port, service, datetime(last_scanned, 'unixepoch') as last_scanned, response FROM scan_results LIMIT 10;"
   ```

4. Verify out-of-order handling by checking that only the latest scan per (ip, port, service) is kept:
   ```bash
   docker compose exec processor sqlite3 /data/scan_results.db "SELECT ip, port, service, COUNT(*) as count FROM scan_results GROUP BY ip, port, service HAVING count > 1;"
   ```
   This should return no rows (each combination should appear once)

#### Running Locally (without Docker)

1. Ensure Go 1.20+ is installed

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Start Pub/Sub emulator separately, then run:
   ```bash
   export PUBSUB_EMULATOR_HOST=localhost:8085
   export PUBSUB_PROJECT_ID=test-project
   go run ./cmd/processor -db ./scan_results.db
   ```

To help set expectations, we believe you should aim to take no more than 4 hours on this task.

We understand that you have other responsibilities, so if you think you’ll need more than 5 business days, just let us know when you expect to send a reply.

Please don’t hesitate to ask any follow-up questions for clarification.
