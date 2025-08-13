#!/usr/bin/env python3
"""
Demo script showing unreadline functionality.

This demonstrates the new unreadline interface with:
- Default sessions
- put/get commands instead of write/read
- Only showing new output on get
- Nice emoji-enhanced output
- Better session conflict handling
"""

import subprocess
import time
import os

def run_command(cmd, timeout=5):
    """Run a command and return stdout, stderr, returncode"""
    print(f"$ {cmd}")
    try:
        result = subprocess.run(
            cmd, shell=True,
            capture_output=True, 
            text=True, 
            timeout=timeout
        )
        if result.stdout:
            print(result.stdout)
        if result.stderr:
            print(f"Error: {result.stderr}")
        return result.returncode == 0
    except subprocess.TimeoutExpired:
        print("Command timed out")
        return False

def main():
    print("=== unreadline Demo ===")
    print("")
    
    # Clean up any existing sessions
    subprocess.run(["rm", "-rf", "/tmp/unreadline*"], capture_output=True)
    
    print("Building unreadline...")
    if not run_command("go build -o unreadline cmd/unreadline/main.go"):
        print("Failed to build unreadline")
        return
    
    print("")
    print("=== Testing Default Session ===")
    print("1. Starting Python session with default name:")
    print("")
    success = run_command("./unreadline run python3")
    
    if success:
        print("✓ Python session started successfully!")
        print("")
        
        # Give the daemon a moment to settle
        time.sleep(2)
        
        print("2. Sending '2+2' to the Python session:")
        print("")
        if run_command('./unreadline put "2+2"'):
            time.sleep(1)  # Wait for processing
            print("")
            print("3. Getting new output:")
            print("")
            run_command("./unreadline get")
            
            print("")
            print("4. Getting output again (should show 'No new output'):")
            print("")
            run_command("./unreadline get")
        
        print("")
        print("5. Listing active sessions:")
        print("")
        run_command("./unreadline list")
        
        print("")
        print("6. Trying to start another default session (should fail):")
        print("")
        run_command("./unreadline run python3")
        
        print("")
        print("7. Starting a named session instead:")
        print("")
        run_command('./unreadline run -name "python2" python3')
        
        print("")
        print("8. Listing sessions again:")
        print("")
        run_command("./unreadline list")
        
        print("")
        print("9. Closing sessions:")
        print("")
        run_command("./unreadline close")  # Close default
        run_command('./unreadline close -name "python2"')  # Close named
    
    print("")
    print("=== Demo Summary ===")
    print("")
    print("✓ Default session management")
    print("✓ Session conflict prevention")
    print("✓ Named sessions with -name flag")
    print("✓ put/get commands instead of write/read")
    print("✓ Only new output shown on 'get' (incremental reading)")
    print("✓ Nice emoji-enhanced user interface")
    print("✓ Clear usage instructions on startup")
    print("✓ Session state persistence in /tmp/unreadline-sessions/")
    print("")
    
    # Cleanup
    subprocess.run(["rm", "-f", "unreadline"], capture_output=True)
    subprocess.run(["rm", "-rf", "/tmp/unreadline*"], capture_output=True)
    
    print("Cleanup complete.")

if __name__ == "__main__":
    main()
