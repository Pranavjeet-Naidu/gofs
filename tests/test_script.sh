#!/bin/bash

set -u


FUSE_BINARY="./Gofs"
TEST_DIR="./Gofs_test_env"
LOWER_DIR="$TEST_DIR/lower"
UPPER_DIR="$TEST_DIR/upper"
MOUNT_DIR="$TEST_DIR/mnt"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

cleanup() {
    echo "Cleaning up..."
    if command -v fusermount >/dev/null 2>&1; then
        fusermount -u "$MOUNT_DIR" 2>/dev/null || true
    elif command -v fusermount3 >/dev/null 2>&1; then
        fusermount3 -u "$MOUNT_DIR" 2>/dev/null || true
    else
        umount "$MOUNT_DIR" 2>/dev/null || true
    fi

    if [ -n "${FUSE_PID:-}" ]; then
        wait "$FUSE_PID" 2>/dev/null || true
    fi
    rm -rf "$TEST_DIR"
}

trap cleanup EXIT

echo "Starting Mini-UnionFS Test Suite..."

# Pre-cleanup any stale mounts
if [ -d "$MOUNT_DIR" ]; then
    fusermount -u "$MOUNT_DIR" 2>/dev/null || fusermount3 -u "$MOUNT_DIR" 2>/dev/null || umount -l "$MOUNT_DIR" 2>/dev/null || true
fi

# 1. Setup - Create fresh test environment
rm -rf "$TEST_DIR"
mkdir -p "$LOWER_DIR" "$UPPER_DIR" "$MOUNT_DIR"

echo "base_only_content" > "$LOWER_DIR/base.txt"
echo "to_be_deleted" > "$LOWER_DIR/delete_me.txt"

# 2. Start the Filesystem 
"$FUSE_BINARY" "$LOWER_DIR" "$UPPER_DIR" "$MOUNT_DIR" &
FUSE_PID=$!
sleep 1 # Wait for mount to stabilize

if ! kill -0 "$FUSE_PID" 2>/dev/null; then
    echo -e "${RED}FAILED${NC}: FUSE process exited early"
    exit 1
fi

# Test 1: Layer Visibility 
echo -n "Test 1: Layer Visibility... "
if grep -q "base_only_content" "$MOUNT_DIR/base.txt"; then 
    echo -e "${GREEN}PASSED${NC}"
else 
    echo -e "${RED}FAILED${NC}"
fi

# Test 2: Copy-on-Write [cite: 102-113]
echo -n "Test 2: Copy-on-Write... "
echo "modified content" >> "$MOUNT_DIR/base.txt" 2>/dev/null

if grep -q "modified content" "$MOUNT_DIR/base.txt" 2>/dev/null && \
   grep -q "modified content" "$UPPER_DIR/base.txt" 2>/dev/null && \
   ! grep -q "modified content" "$LOWER_DIR/base.txt" 2>/dev/null; then
    echo -e "${GREEN}PASSED${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi

# Test 3: Whiteout mechanism [cite: 114-122]
echo -n "Test 3: Whiteout mechanism... "
rm -f "$MOUNT_DIR/delete_me.txt" 2>/dev/null

# Check: hidden in mount, exists in lower, whiteout marker in upper 
if [ ! -f "$MOUNT_DIR/delete_me.txt" ] && \
   [ -f "$LOWER_DIR/delete_me.txt" ] && \
   [ -f "$UPPER_DIR/.wh.delete_me.txt" ]; then
    echo -e "${GREEN}PASSED${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi

echo "Test Suite Completed."
