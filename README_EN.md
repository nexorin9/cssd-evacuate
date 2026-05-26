# CSSD-Evacuate — Emergency Sterilization Package Rescheduling Route Planner

## Project Overview

Models emergency rescheduling of sterilization packages after a temporary surgery cancellation as a **Constraint Satisfaction Problem (CSP)**, outputting the nearest valid time slot within 30 seconds that satisfies "sterilization waiting time + attending surgeon availability + no cascading delays to other surgeries".

Key Features:
- **Temporal Constraint Solving Engine**: Backtracking search with forward checking, 30-second timeout mechanism
- **Sterilization Cycle Modeling**: Supports standard sterilization (30-60 min) and rapid sterilization (15-20 min)
- **Cascading Delay Calculation**: Evaluates the impact of a single surgery overrun on all subsequent surgeries
- **Multi-Platform Output**: ASCII route map, printable cards, WeChat Work push notifications

## Tech Stack

- **Golang**: Core CSP solving engine
- **TypeScript/Node.js**: API service layer + CLI client

## Quick Start

### Golang Backend

```bash
cd cssd-evacuate
go mod init cssd-evacuate
go build -o bin/evacuate ./cmd/cli
./bin/evacuate evacuate --package-id PKG001 --cancel-id OP001
```

### TypeScript/Node.js API

```bash
cd ts-api
npm install
npm run dev
```

## Core Constraints

1. **Sterilization Cycle Constraint**: The earliest time a sterilization package can arrive at the operating room = sterilization completion time + safety buffer time
2. **Surgeon Availability Constraint**: The attending surgeon is available during specific time slots
3. **Operating Room Occupancy Constraint**: Only one surgery can be performed in the same operating room at the same time
4. **Cascading Delay Constraint**: Evaluation of the impact of a single surgery overrun on subsequent surgeries

## Output Example

```
╔══════════════════════════════════════════════════════════════╗
║        Emergency Sterilization Package Route Map — PKG001    ║
╠══════════════════════════════════════════════════════════════╣
│ Time        Event                    Operating Room  Surgeon  │
├──────────────────────────────────────────────────────────────┤
│ 14:30      Sterilization complete    CSSD         —         │
│ 14:50      Delivered to OR           OR-03         —         │
│ 15:00      Surgery begins            OR-03         Dr. Zhang │
│ 15:45      Surgery completes         OR-03         Dr. Zhang │
╚══════════════════════════════════════════════════════════════╝
```

## Use Cases

- Rescheduling of sterilization packages after temporary surgery cancellation
- Priority dispatching of sterilization packages for emergency surgeries
- Emergency scheduling when operating room resources are constrained

## License

MIT

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
