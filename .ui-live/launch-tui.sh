#!/usr/bin/env bash
# Launch the OPENTRINITY TUI against the already-running demo instance.
# Requires an interactive terminal (the TUI refuses non-TTY stdin/stdout).

set -u
cd /c/Users/ai9/Documents/opentrinity || exit 1
export OT_USER_DATA="/c/Users/ai9/Documents/opentrinity/.demo-userdata"
echo "OPENTRINITY TUI - attached to the running instance (generation 2)"
echo "Data dir: $OT_USER_DATA"
echo
./dist/opentrinity.exe tui
echo
echo "TUI exited. Press Enter to close this window."
read -r _
