# Task: put three instances on Fly.io

Type: task
Status: open
Blocked by: 01, 10, 11

## Question

Do one public demo and two private instances run on their own public addresses?

## Context

- Expected cost: about $6.57 per 30 days always on, less when idle. [Facts](../assets/facts.md), section Server.
- The deployment files and private Worlds are in the private repo of [ticket 1](01-task-create-the-private-repo.md).

## Plan

1. Ask the owner: which Worlds and names the instances get, and which region. He creates the account and the OpenRouter key with a daily limit of $1, and enters the secrets himself.
2. One small image of the Go program, without the text checker at first. Check that 256 MB is enough.
3. **The demo:** one Machine (`--ha=false`), because a visitor's engine lives in one process. It stops when idle and never suspends, because suspend writes memory to disk. No volume. No swap to disk.
4. **The private instances:** one Machine and one volume each, with a password. Settle how the database is backed up, and restore one backup as a test.
5. Set a spending alert if Fly.io has one. Write down how to deploy, go back one version, change a key and take the demo offline quickly.
6. Look at the logs of the host. They hold addresses of visitors, and the privacy notice must be true about that.

## Done when

1. The three addresses work over HTTPS. A private World shows only on its own instance.
2. A Game on the demo goes on after its Machine stopped and started again.
3. **Outside check:** the owner plays the demo on another device, outside his network.
4. The Answer records the real memory use and the cost after one week.
