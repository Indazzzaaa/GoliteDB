# Why Wall?

- We introduced wall in our design so that we can ensure durability of our system.
- What if we write data to memTable and before saving to file it went off.(Corruption state)
- We introduced WAL(write Ahead logs) with these sequence of steps
  - Write to file -> Sync -> Write to memtable
  - On Start Replay the Log file.
