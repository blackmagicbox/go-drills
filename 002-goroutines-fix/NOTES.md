# 002 — My notes

## Prediction (before running)
- Which test fails:
The leak test
- Leak count I expect:
10
- Why:
Because the timeout is 5ms and the Probe takes 50

## Exact failure message

## Fix 1

## Fix 2

## Leak vs deadlock (one sentence)
(talking about channels and goroutines) A leak is a channel that never closes, occupying space on the stack and refferences alive (GC cannot clean them ) A deadlock is when the how process halts waiting of a channel to be drained. 

## Why the caller can't drain it (one sentence)
