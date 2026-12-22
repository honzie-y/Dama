> This project is currently under active development.
# Dama (打马) — A 3D Strategy Board Game

A full-stack web-based recreation of Dama, a traditional Chinese board game, combining historical gameplay mechanics with interactive 3D graphics and computer-controlled opponents.

## Overview

This project aims to bring a traditional Chinese board game into a modern digital environment while preserving its original gameplay mechanics.

The application features an interactive 3D environment built with Three.js, custom models created in Blender, and a Python backend responsible for game logic and state management.

## Features

- Interactive 3D game board
- Custom traditional Chinese pavilion modeled in Blender
- Implementation of traditional Dama gameplay rules
- Server-side game state management and move validation
- Real-time client-server communication via WebSockets
- AI opponent for single-player gameplay (planned)

## Tech Stack

| Layer | Technologies |
|---|---|
| Frontend | React, Three.js, React Three Fiber |
| Backend | Python, FastAPI |
| Communication | WebSocket |
| 3D Modeling | Blender |
| Package Management | npm, uv |

## System Architecture

The application separates 3D rendering and user interaction from the core game logic.

### Frontend

- 3D scene rendering and camera control
- Game board and piece visualization
- Player interaction
- Game state synchronization

### Backend

- Game state management
- Dice roll processing
- Move validation and rule enforcement
- Turn management
- WebSocket connection management

### Game AI

A computer-controlled opponent will be developed to evaluate game states and select legal moves based on strategic decision-making algorithms.

## Getting Started

### Prerequisites

- Node.js
- Python
- uv

### Frontend

Navigate to the frontend directory, install dependencies, and start the development server.

### Backend

Navigate to the backend directory, synchronize Python dependencies using uv, and start the FastAPI development server.

## Roadmap

- [ ] Complete the 3D game environment
- [ ] Implement the core game rules
- [ ] Implement game state management
- [ ] Establish WebSocket communication
- [ ] Integrate frontend and backend
- [ ] Develop an AI opponent
- [ ] Add automated tests
- [ ] Deploy the application

## Motivation

This project explores how modern web technologies can be used to preserve and reimagine traditional board games while addressing technical challenges in 3D rendering, complex game logic, real-time communication, and artificial intelligence.
