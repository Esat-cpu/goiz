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

The administrator access code is printed to the terminal
when the server starts.

### Accessing the Game

- Player: http://localhost:8080
- Administrator: http://localhost:8080/admin

Use the administrator access code to log in to the
administration interface.

Players on the same local network can join by visiting
the server's local IP address on port 8080.

An internet connection is not required once the
dependencies have been downloaded.
