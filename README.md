<p align="center">
  <img src="assets/logo.svg" width="300" alt="Ready, Go!">
</p>

<p align="center">
  A real-time multiplayer quiz game written in Go.
</p>

## Overview

Ready, Go! is a browser-based multiplayer quiz game designed
to run on a local network without requiring internet access.

The project explores Go's suitability for concurrent network
applications, with an emphasis on resource efficiency,
connection management, simplicity and ease of deployment.

## Features

- Real-time communication over WebSockets
- Multiplayer lobby and session management
- Local network IP detection and offline QR code join
- Timed questions and speed-based scoring
- Personalised answer feedback and answer distribution
- Live leaderboards and a final podium
- Automatic reconnection and game state recovery
- Player presence tracking
- Administrator-controlled game progression
- Responsive interface with light and dark themes

## Technologies

- Go
- WebSockets (coder/websocket)
- QR code generation (skip2/go-qrcode)
- HTML, CSS and vanilla JavaScript

## Getting Started

### Prerequisites

- Go 1.27 or later
- A modern web browser

### Running the Server

From the project directory, run:

```sh
go run .
```

The player join URL (using the detected local IPv4 address)
and the administrator access code are printed to the terminal
when the server starts. To override the detected IP address,
pass the `-ip` flag (for example, `go run . -ip 192.168.1.10`).

### Accessing the Game

- Player: `http://<local-ip>:8080` (or scan the QR code on the admin screen)
- Administrator: `http://<local-ip>:8080/admin` (or `http://localhost:8080/admin` on the host machine)

Use the administrator access code to log in to the
administration interface.

Once logged in, the administrator lobby displays a QR code
and the local network join URL. Players on the same local
network can join immediately by scanning the QR code with
their device or opening the join URL in a browser.

An internet connection is not required once the
dependencies have been downloaded.
