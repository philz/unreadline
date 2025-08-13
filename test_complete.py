#!/usr/bin/env python3
import subprocess
import time
import tempfile
import os

def run_command(cmd, timeout=5):
    """Run a command and return (stdout, stderr, returncode)"""
    try:
        result = subprocess.run(
            cmd.split(), 
            capture_output=True, 
            text=True, 
            timeout=timeout
        )
        return result.stdout, result.stderr, result.returncode
    except subprocess.TimeoutExpired:
        return "", "TIMEOUT", -1

def test_aiwrap():
    # Clean up any existing sessions
    subprocess.run(["rm", "-rf", "/tmp/aiwrap*"], capture_output=True)
    
    print("=== Testing aiwrap functionality ===\n")
    
    # Test 1: Run python3
    print("1. Testing 'aiwrap run python3'...")
    stdout, stderr, code = run_command("./aiwrap-final run python3")
    print(f"Return code: {code}")
    print(f"Output: {stdout}")
    if stderr:
        print(f"Error: {stderr}")
    
    if code == 0 and "Started python3 with id python3-1" in stdout:
        print("✓ PASS: Python session started successfully")
    else:
        print("✗ FAIL: Failed to start Python session")
        return False
    
    # Small delay to let the session stabilize
    time.sleep(1)
    
    # Test 2: List sessions
    print("\n2. Testing 'aiwrap list'...")
    stdout, stderr, code = run_command("./aiwrap-final list")
    print(f"Output: {stdout}")
    if "python3-1" in stdout:
        print("✓ PASS: Session appears in list")
    else:
        print("✗ FAIL: Session not found in list")
        print(f"Error: {stderr}")
        # Continue testing anyway
    
    # Test 3: Read session output
    print("\n3. Testing 'aiwrap read python3-1'...")
    stdout, stderr, code = run_command("./aiwrap-final read python3-1")
    print(f"Output: {stdout}")
    if "Python 3." in stdout and ">>>" in stdout:
        print("✓ PASS: Can read session output")
    else:
        print("✗ FAIL: Cannot read session output")
        print(f"Error: {stderr}")
        # Continue testing anyway
    
    # Test 4: Write to session
    print("\n4. Testing 'aiwrap write python3-1 \"2+2\"'...")
    stdout, stderr, code = run_command('./aiwrap-final write python3-1 "2+2"')
    print(f"Return code: {code}")
    print(f"Output: {stdout}")
    if stderr:
        print(f"Error: {stderr}")
    
    if code == 0:
        print("✓ PASS: Write command succeeded")
        if "4" in stdout:
            print("✓ PASS: Got expected output (4)")
        else:
            print("✗ FAIL: Did not get expected output (4)")
    else:
        print("✗ FAIL: Write command failed")
    
    # Test 5: Close session
    print("\n5. Testing 'aiwrap close python3-1'...")
    stdout, stderr, code = run_command("./aiwrap-final close python3-1")
    print(f"Output: {stdout}")
    if code == 0 and "Closed session python3-1" in stdout:
        print("✓ PASS: Session closed successfully")
    else:
        print("✗ FAIL: Failed to close session")
        print(f"Error: {stderr}")
    
    print("\n=== Test completed ===\n")
    return True

if __name__ == "__main__":
    test_aiwrap()
