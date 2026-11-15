package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if err := runFileIODemo(); err != nil {
		fmt.Fprintln(os.Stderr, "file I/O example failed:", err)
		os.Exit(1)
	}
}

func runFileIODemo() (err error) {
	fmt.Println("Welcome to File I/O in Go")

	// Use a temporary directory so the lesson does not leave files behind.
	workspace, err := os.MkdirTemp("", "go-file-io-*")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(workspace); cleanupErr != nil && err == nil {
			err = fmt.Errorf("remove temporary directory: %w", cleanupErr)
		}
	}()

	dataDir := filepath.Join(workspace, "data")
	// MkdirAll creates missing parent directories; the permission bits are
	// subject to the process umask and platform-specific filesystem rules.
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	fmt.Println("\n1. Create directories and construct paths with filepath")

	filePath := filepath.Join(dataDir, "notes.txt")
	initialText := "Go makes file I/O straightforward.\nFiles should always be closed.\n"

	// os.Create creates a file or truncates it if it already exists.
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("create notes file: %w", err)
	}
	written, writeErr := io.WriteString(file, initialText)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write notes file: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close notes file: %w", closeErr)
	}
	fmt.Printf("2. Wrote %d bytes with os.Create and io.WriteString\n", written)

	// OpenFile supports explicit flags such as append and write-only.
	file, err = os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open notes file for appending: %w", err)
	}
	_, writeErr = io.WriteString(file, "This line was appended.\n")
	closeErr = file.Close()
	if writeErr != nil {
		return fmt.Errorf("append to notes file: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close appended file: %w", closeErr)
	}
	fmt.Println("\n3. Append without replacing existing contents")

	// ReadFile is convenient for small files; it loads the entire file.
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read notes file: %w", err)
	}
	fmt.Printf("4. Read the whole file with os.ReadFile:\n%s", content)

	// Open plus io.Copy streams data rather than requiring a byte slice for
	// each read. bytes.Buffer is the in-memory destination in this example.
	file, err = os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open notes file for streaming: %w", err)
	}
	var streamed bytes.Buffer
	copied, copyErr := io.Copy(&streamed, file)
	closeErr = file.Close()
	if copyErr != nil {
		return fmt.Errorf("stream notes file: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close streamed file: %w", closeErr)
	}
	fmt.Printf("\n5. Streamed %d bytes with os.Open and io.Copy\n", copied)

	// bufio.Scanner is convenient for line-by-line processing. Always check
	// Scanner.Err after the loop to catch read failures.
	file, err = os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open notes file for scanning: %w", err)
	}
	scanner := bufio.NewScanner(file)
	// Scanner's default maximum token size is 64 KiB; raise it here for
	// examples that may contain longer lines.
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	fmt.Println("\n6. Read lines with bufio.Scanner:")
	for scanner.Scan() {
		fmt.Println("-", scanner.Text())
	}
	scanErr := scanner.Err()
	closeErr = file.Close()
	if scanErr != nil {
		return fmt.Errorf("scan notes file: %w", scanErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close scanned file: %w", closeErr)
	}

	// bufio.Writer batches small writes. Flush is required to send buffered
	// bytes to the underlying file before it is closed or read.
	bufferedPath := filepath.Join(dataDir, "buffered.txt")
	file, err = os.Create(bufferedPath)
	if err != nil {
		return fmt.Errorf("create buffered file: %w", err)
	}
	writer := bufio.NewWriter(file)
	if _, err := writer.WriteString("Buffered writes are flushed explicitly.\n"); err != nil {
		if closeErr := file.Close(); closeErr != nil {
			return errors.Join(
				fmt.Errorf("write buffered file: %w", err),
				fmt.Errorf("close buffered file: %w", closeErr),
			)
		}
		return fmt.Errorf("write buffered file: %w", err)
	}
	if err := writer.Flush(); err != nil {
		if closeErr := file.Close(); closeErr != nil {
			return errors.Join(
				fmt.Errorf("flush buffered file: %w", err),
				fmt.Errorf("close buffered file: %w", closeErr),
			)
		}
		return fmt.Errorf("flush buffered file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close buffered file: %w", err)
	}
	fmt.Println("\n7. Write through bufio.Writer and explicitly flush")

	// Stat returns metadata; ReadDir lists the contents of a directory.
	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("stat notes file: %w", err)
	}
	fmt.Printf("\n8. File metadata: name=%s size=%d bytes mode=%s\n",
		info.Name(), info.Size(), info.Mode())
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return fmt.Errorf("list data directory: %w", err)
	}
	fmt.Print("Directory entries:")
	for _, entry := range entries {
		fmt.Print(" ", entry.Name())
	}
	fmt.Println()

	// Check expected filesystem errors with errors.Is.
	_, err = os.Open(filepath.Join(dataDir, "missing.txt"))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("\n9. errors.Is detects a missing file")
	} else if err != nil {
		return fmt.Errorf("check missing file: %w", err)
	} else {
		return errors.New("expected missing file to return os.ErrNotExist")
	}

	// Rename and remove demonstrate basic file lifecycle operations.
	renamedPath := filepath.Join(dataDir, "renamed.txt")
	if err := os.Rename(bufferedPath, renamedPath); err != nil {
		return fmt.Errorf("rename buffered file: %w", err)
	}
	if err := os.Remove(renamedPath); err != nil {
		return fmt.Errorf("remove renamed file: %w", err)
	}
	fmt.Println("\n10. Renamed and removed a file")

	return nil
}
