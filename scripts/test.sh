#!/bin/bash
# Run the tests and keep only the end of the output, so the log stays short.
set -eo pipefail
go test -v ./... 2>&1 | tail -n 40
