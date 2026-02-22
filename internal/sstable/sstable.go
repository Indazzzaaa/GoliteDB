package sstable

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

// Write creates a new SSTable file from given data map
func Write(path string, data map[string]string) error {

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()

	writer := bufio.NewWriter(file)

	//collect keys
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}

	// sort keys
	sort.Strings(keys)

	// Write sorted entries
	for _, k := range keys {
		line := k + "=" + data[k] + "\n"
		_, err := writer.WriteString(line)
		if err != nil {
			return err
		}
	}

	// flush buffer
	if err := writer.Flush(); err != nil {
		return err
	}

	return nil

}

// Get searches for a key inside an SSTable file.
func Get(path string, key string) (string, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer file.Close()

	var entries []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		entries = append(entries, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", false, err
	}

	// binary search
	low := 0
	high := len(entries) - 1

	for low <= high {
		mid := (low + high) / 2

		parts := strings.SplitN(entries[mid], "=", 2)
		currentKey := parts[0]

		if currentKey == key {
			if len(parts) == 2 {
				return parts[1], true, nil
			}
			return "", true, nil
		}

		if currentKey < key {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return "", false, nil
}
