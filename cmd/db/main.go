package main

import (
	"bufio"
	"fmt"
	"golitedb/internal/command"
	"golitedb/internal/memtable"
	"golitedb/internal/sstable"
	"golitedb/internal/wal"
	"os"
	"sort"
	"strings"
	"time"
)

func main() {

	fmt.Println("goliteDB started")

	mt := memtable.New()

	walPath := "data/wal.log"
	const flushThreshold = 128

	w, err := wal.New(walPath)
	if err != nil {
		fmt.Println("failed to open WAL:", err)
		return

	}

	err = w.Replay(func(record string) error {
		cmd, err := command.Parse(record)
		if err != nil {
			return err
		}

		switch cmd.Type {
		case command.CommandSet:
			mt.Set(cmd.Key, cmd.Value)
		case command.CommandDelete:
			mt.Delete(cmd.Key)
		}

		return nil
	})

	if err != nil {
		fmt.Println("WAL replay failed:", err)
		return
	}

	fmt.Println("WAL replay complete")

	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()

		cmd, err := command.Parse(input)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		if cmd.Type == command.CommandExit {
			fmt.Println("bye 👋")
			break
		}

		switch cmd.Type {
		case command.CommandSet:
			{
				record := fmt.Sprintf("SET %s %s", cmd.Key, cmd.Value)

				if err := w.Append(record); err != nil {
					fmt.Println("wal append error:", err)
					continue
				}

				if err := w.Sync(); err != nil {
					fmt.Println("wal sync error:", err)
					continue
				}

				mt.Set(cmd.Key, cmd.Value)
				fmt.Println("OK")

				// flush to SSTable on threshold reach
				if mt.Size() >= flushThreshold {
					fmt.Println("flushing memtable to SSTable...")

					// create unique filename
					filename := fmt.Sprintf("data/sstable-%d.db", time.Now().UnixNano())

					//write snapshot
					if err := sstable.Write(filename, mt.Snapshot()); err != nil {
						fmt.Println("sstable write error:", err)
						continue
					}

					// reset memtable
					mt.Reset()

					// reset WAL
					if err := w.Reset(); err != nil {
						fmt.Println("Wal reset error:", err)
						continue
					}

					fmt.Println("flush complete")

					// Check if too many SSTables
					files, _ := os.ReadDir("data")

					var sstFiles []string
					for _, f := range files {
						name := f.Name()
						if strings.HasPrefix(name, "sstable-") && strings.HasSuffix(name, ".db") {
							sstFiles = append(sstFiles, "data/"+name)
						}
					}

					if len(sstFiles) >= 3 {
						fmt.Println("running compaction...")

						newFile := fmt.Sprintf("data/sstable-compacted-%d.db", time.Now().UnixNano())

						if err := sstable.Compact(sstFiles, newFile); err != nil {
							fmt.Println("compaction error:", err)
						} else {
							// delete old files
							for _, path := range sstFiles {
								os.Remove(path)
							}
							fmt.Println("compaction complete")
						}
					}

				}

			}

		case command.CommandGet:
			{
				// 1️⃣ Check memtable first
				val, ok := mt.Get(cmd.Key)
				if ok {
					fmt.Println(val)
					break
				}

				// 2️⃣ Check SSTables (newest first)
				files, err := os.ReadDir("data")
				if err != nil {
					fmt.Println("read dir error:", err)
					break
				}

				// collect sstable files
				var sstFiles []string
				for _, f := range files {
					name := f.Name()
					if strings.HasPrefix(name, "sstable-") && strings.HasSuffix(name, ".db") {
						sstFiles = append(sstFiles, "data/"+name)
					}
				}

				// sort newest first (reverse lexicographically works due to timestamp naming)
				sort.Sort(sort.Reverse(sort.StringSlice(sstFiles)))

				found := false

				for _, path := range sstFiles {
					val, ok, err := sstable.Get(path, cmd.Key)
					if err != nil {
						fmt.Println("sstable read error:", err)
						break
					}
					if ok {
						fmt.Println(val)
						found = true
						break
					}
				}

				if !found {
					fmt.Println("(nil)")
				}
			}

		case command.CommandDelete:
			{
				record := fmt.Sprintf("DELETE %s", cmd.Key)

				if err := w.Append(record); err != nil {
					fmt.Println("wal append error:", err)
					continue
				}

				if err := w.Sync(); err != nil {
					fmt.Println("wal sync error:", err)
					continue
				}

				mt.Delete(cmd.Key)
				fmt.Println("OK")
			}

		}

	}
}
