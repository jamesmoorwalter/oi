#!/bin/bash

# Build the binary first to ensure we test the latest version
# Build the binary first to ensure we test the latest version
# using . instead of main.go is safer for modules
go build -ldflags "-s -w" -o bin/oi-bench .

echo "Running Speed Test for 'oi'..."
echo "------------------------------------------------"

# Function to measure time using Python for cross-platform nanosecond precision
# Function to measure time using Python for cross-platform nanosecond precision
time_command() {
    local cmd="$1"
    local name="$2"
    
    # Run once to warm up (OS cache)
    eval "$cmd" > /dev/null 2>&1
    
    # Use python to measure loop time for better precision on macOS
    # We use 50 iterations for better statistical significance
    local duration=$(python3 -c "
import time
import os

start = time.time()
count = 1000
for i in range(count):
    os.system('$cmd > /dev/null 2>&1')
end = time.time()
print((end - start) * 1000 / count)
")
    
    # Format to 2 decimal places
    local avg_ms=$(printf "%.2f" $duration)
    
    echo "[$name] Average over 1000 runs: ${avg_ms}ms"
}

# 1. Version (Simple print)
time_command "./bin/oi-bench -v" "Version Check"

# 2. Config (Load JSON)
# We can't really test 'oi config' easily as it is interactive, 
# but we can test a command that loads config like 'oi list' (if it exists/works without interaction)
# 2. Config/DB (Load JSON)
# 'checkpoints' command loads the DB.
time_command "./bin/oi-bench checkpoints" "Checkpoints (DB Load)"

# 3. Back-Jump (Stack JSON)
# This mimics 'oi' with no args. 
time_command "./bin/oi-bench" "Back-Jump (Lazy Load)"

# 4. Directory Listing (Custom vs System)
time_command "./bin/oi-bench ls" "oi ls (Custom Go)"
time_command "ls" "System ls"

# 5. Stats (Hits DB + learning engine)
time_command "./bin/oi-bench stats" "Stats (DB + Learning)"

# 6. Baseline comparison (Shell overhead)
time_command "cd ." "System cd (Shell Builtin)"

echo "------------------------------------------------"
echo "Done."
