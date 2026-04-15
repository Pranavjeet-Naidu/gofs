#!/bin/bash


FUSE_BINARY="./Gofs"
TEST_DIR="./Gofs_test_env"
LOWER_DIR="$TEST_DIR/lower"
UPPER_DIR="$TEST_DIR/upper"
MOUNT_DIR="$TEST_DIR/mnt"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo "Starting Mini-UnionFS Test Suite..."

# 1. Setup - Create fresh test environment
rm -rf "$TEST_DIR"
mkdir -p "$LOWER_DIR" "$UPPER_DIR" "$MOUNT_DIR"

echo "base_only_content" > "$LOWER_DIR/base.txt"
echo "to_be_deleted" > "$LOWER_DIR/delete_me.txt"

# 2. Start the Filesystem 
$FUSE_BINARY "$LOWER_DIR" "$UPPER_DIR" "$MOUNT_DIR"
sleep 1 # Wait for mount to stabilize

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

if [ $(grep -c "modified content" "$MOUNT_DIR/base.txt" 2>/dev/null) -eq 1 ] && \
   [ $(grep -c "modified content" "$UPPER_DIR/base.txt" 2>/dev/null) -eq 1 ] && \
   [ $(grep -c "modified content" "$LOWER_DIR/base.txt" 2>/dev/null) -eq 0 ]; then
    echo -e "${GREEN}PASSED${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi

# Test 3: Whiteout mechanism [cite: 114-122]
echo -n "Test 3: Whiteout mechanism... "
rm "$MOUNT_DIR/delete_me.txt" 2>/dev/null

# Check: hidden in mount, exists in lower, whiteout marker in upper 
if [ ! -f "$MOUNT_DIR/delete_me.txt" ] && \
   [ -f "$LOWER_DIR/delete_me.txt" ] && \
   [ -f "$UPPER_DIR/.wh.delete_me.txt" ]; then
    echo -e "${GREEN}PASSED${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi

# 3. Teardown 
echo "Cleaning up..."
fusermount -u "$MOUNT_DIR" 2>/dev/null || umount "$MOUNT_DIR" 2>/dev/null
rm -rf "$TEST_DIR"

echo "Test Suite Completed."