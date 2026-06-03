#!/bin/bash
set -e
cd /home/cjunior1/projetos/kiro/billing
go build ./... && echo "BUILD OK"
go test ./pkg/logger/... -v -count=1 && echo "TESTS OK"
