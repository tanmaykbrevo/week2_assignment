# Hash Generation Service

A full-stack web application that generates and stores **deterministic, short hashes** for alphanumeric inputs using SHA-256 encoded in Base62. Built with a **Go REST API** backend and a **React** frontend.

---

## Table of Contents

- [Overview](#overview)
- [How the Hash Function Works](#how-the-hash-function-works)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [API Reference](#api-reference)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)

---

## Overview

- Enter any **alphanumeric** string (`A–Z`, `a–z`, `0–9`)
- Get back a **10-character Base62 hash** — short, URL-safe, and unique
- The same input always produces the **same hash** (deterministic / idempotent)
- Hashes and their original inputs are persisted in **MongoDB**
- Look up any hash to retrieve the original input and creation timestamp

---

## How the Hash Function Works

### Step 1 — SHA-256 digest

```go
sum := sha256.Sum256([]byte(input))
```

The Go standard library's `crypto/sha256` package computes the **SHA-256** digest of the UTF-8 encoded input. SHA-256 produces a fixed-length **32-byte (256-bit)** output.

**Why SHA-256?**
- **Deterministic** — the same input always yields the exact same 32-byte digest, which is essential for idempotent hash generation.
- **Uniform distribution** — the output bytes are statistically well-distributed across the 0–255 range, which is critical for the Base62 step to produce evenly-spread characters.
- **Standard library, zero dependencies** — no external package needed; `crypto/sha256` ships with Go.
- **Collision resistance** — the probability of two different inputs producing the same 32-byte digest is astronomically small (~2⁻¹²⁸ for a birthday attack), meaning the hash space is effectively unique for any realistic input set.

> SHA-256 is a **one-way function**: given a hash you cannot reverse-engineer the original input. The original input is stored in MongoDB alongside the hash specifically so that lookups remain possible.

---

### Step 2 — Base62 encoding

```go
const base62Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
const hashLength  = 10

func toBase62(data []byte, length int) string {
    result := make([]byte, length)
    for i := 0; i < length; i++ {
        result[i] = base62Chars[int(data[i])%len(base62Chars)]
    }
    return string(result)
}
```

Each of the first **10 bytes** of the SHA-256 digest is mapped to one character in the Base62 alphabet via modulo 62.

| Symbol set | Count | Characters |
|---|---|---|
| Uppercase letters | 26 | `A–Z` |
| Lowercase letters | 26 | `a–z` |
| Digits | 10 | `0–9` |
| **Total** | **62** | |

**Why Base62 instead of hex or Base64?**

| Encoding | Output for 10 chars | URL-safe? | Characters |
|---|---|---|---|
| Hex | 20 chars for 10 bytes | Yes | `0–9`, `a–f` only |
| Base64 | Uses `+`, `/`, `=` | No (needs URL-encoding) | 64 chars |
| **Base62** | **10 chars** | **Yes** | Letters + digits only |

Base62 is the sweet spot: it is **URL-safe with no special characters**, more compact than hex, and avoids the `+`, `/`, `=` characters of Base64 that require percent-encoding in URLs.

**Hash space size:**

```
62^10 = 839,299,365,868,340,224
```

Over **839 quadrillion** possible hashes from 10 characters, which is more than sufficient for any practical set of unique inputs.

---

### Step 3 — Idempotency & race-condition safety

```
POST /generate { "input": "hello123" }
  │
  ├─ FindOne(input) → record found → return existing record  (idempotent path)
  │
  └─ ErrNoDocuments → generate hash → InsertOne
       │
       ├─ success → return new record
       │
       └─ DuplicateKeyError (concurrent insert) → FindOne(input) → return record
```

1. **Look before writing** — a `FindOne` on the `input` field is executed first. If a record already exists, it is returned immediately without recomputing the hash.
2. **Insert** — if the input is new, the hash is computed and stored.
3. **Concurrent duplicate handling** — if two requests race and both see `ErrNoDocuments` at step 1, only one insert will succeed. The loser gets a `DuplicateKeyError` and falls back to a second `FindOne` to return the winner's stored record. This guarantees **exactly-once storage** even under concurrent load.

MongoDB enforces uniqueness at the database level via **unique indexes** on both `input` and `hash` fields, making this guarantee durable.

---

## Architecture

```
┌──────────────────────────────────────────────────────┐
│                   React Frontend                      │
│          (Vite dev server — port 5173)                │
│   ┌──────────────────┐  ┌──────────────────────────┐ │
│   │  Generate Section │  │     Lookup Section       │ │
│   │  POST /generate   │  │  GET /hash/{hash}        │ │
│   └────────┬─────────┘  └──────────┬───────────────┘ │
└────────────┼───────────────────────┼─────────────────┘
             │  Vite proxy to :8080  │
┌────────────▼───────────────────────▼─────────────────┐
│                   Go REST API                          │
│              (Gorilla Mux — port 8080)                 │
│                                                        │
│  POST /generate  →  handler → service → db            │
│  GET  /hash/{h}  →  handler → service → db            │
│  GET  /health    →  handler                            │
└────────────────────────────┬─────────────────────────┘
                             │
                ┌────────────▼────────────┐
                │        MongoDB           │
                │   database: hashdb       │
                │   collection: hashes     │
                │                          │
                │  indexes:                │
                │   - hash  (unique)       │
                │   - input (unique)       │
                └──────────────────────────┘
```

---

## Project Structure

```
hash-generation/
├── main.go                  # Entry point; wires router and starts server
├── go.mod / go.sum          # Go module dependencies
├── .env                     # Local environment variables (not committed)
├── .gitignore
│
├── db/
│   └── mongo.go             # MongoDB connection + unique index setup
│
├── handlers/
│   └── hash_handler.go      # HTTP handlers (input validation, JSON response)
│
├── models/
│   └── hash.go              # HashRecord struct (ID, Input, Hash, CreatedAt)
│
├── service/
│   └── hash_service.go      # SHA-256 → Base62 logic, idempotent generation
│
└── ui/                      # React + Vite frontend
    ├── index.html
    ├── vite.config.js        # Dev proxy: /generate, /hash, /health → :8080
    └── src/
        ├── main.jsx
        └── App.jsx           # GenerateSection + LookupSection components
```

---

## API Reference

### `POST /generate`

Generate (or retrieve) the hash for an alphanumeric input.

**Request body**
```json
{ "input": "hello123" }
```

**Rules**
- `input` is required
- Must match `^[a-zA-Z0-9]+$` (letters and digits only)

**201 Created** — new hash generated
```json
{
  "id": "64f1a2b3c4d5e6f7a8b9c0d1",
  "input": "hello123",
  "hash": "Xy3Kp1Lm9Z",
  "created_at": "2024-09-01T12:00:00Z"
}
```

**200 OK** — existing record returned (idempotent, same body shape)

**400 Bad Request**
```json
{ "error": "input must be alphanumeric (A-Z, a-z, 0-9)" }
```

---

### `GET /hash/{hash}`

Look up the original input for a given hash.

**200 OK**
```json
{
  "id": "64f1a2b3c4d5e6f7a8b9c0d1",
  "input": "hello123",
  "hash": "Xy3Kp1Lm9Z",
  "created_at": "2024-09-01T12:00:00Z"
}
```

**404 Not Found**
```json
{ "error": "hash not found" }
```

---

### `GET /health`

Health check.

**200 OK**
```json
{ "status": "ok" }
```

---

## Prerequisites

| Tool | Version |
|---|---|
| Go | 1.21+ |
| Node.js | 18+ |
| MongoDB | 6+ (local or Atlas) |

---

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/<your-username>/hash-generation.git
cd hash-generation
```

### 2. Configure environment variables

```bash
cp .env.example .env
# Edit .env and set MONGO_URI
```

See [Environment Variables](#environment-variables) below.

### 3. Run the backend

```bash
go mod download
go run main.go
# Server starts on :8080
```

### 4. Run the frontend

```bash
cd ui
npm install
npm run dev
# Opens at http://localhost:5173
```

The Vite dev server proxies `/generate`, `/hash/*`, and `/health` to the Go backend on port 8080, so no CORS configuration is needed during development.

---

## Environment Variables

Create a `.env` file in the project root (never commit this file):

```env
# MongoDB connection string
# Local:  mongodb://localhost:27017
# Atlas:  mongodb+srv://<user>:<password>@cluster.mongodb.net/?retryWrites=true
MONGO_URI=mongodb://localhost:27017

# Optional — defaults to 8080
PORT=8080
```

> **Note:** `.env` is in `.gitignore` and will never be pushed to GitHub. Keep your connection string and credentials out of version control.
