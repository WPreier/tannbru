#!/usr/bin/env bash
# Copyright 2026 Ing. Wolfgang Preier
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
set -u
cd "$(dirname "$0")"
ver="dev"
if [ -f ../VERSION ]; then
  ver="$(tr -d '\r\n' < ../VERSION)"
fi
echo "tannbru security report"
echo "version: $ver"
echo "time: $(date -Iseconds 2>/dev/null || date)"
echo
echo "## go"
go version
echo
echo "## modules"
go list -m all
echo
echo "## govulncheck"
if command -v govulncheck >/dev/null 2>&1; then
  govulncheck ./...
  echo "govulncheck exit: $?"
else
  echo "govulncheck fehlt. go install golang.org/x/vuln/cmd/govulncheck@latest"
fi
echo
echo "## bewertung"
echo "Migrationspfad und Algorithmusliste: docs/SECURITY.md"
