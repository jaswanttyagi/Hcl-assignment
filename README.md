# Hcl-assignment

# Live Polling Application

A real-time polling application where users can create polls, share them with others, and view live voting results without refreshing the page.

## Features

- **User Authentication:** Signup and login using JWT-based authentication.
- **Create Polls:** Authenticated users can create polls with a question and multiple options.
- **Share Polls:** Generate a shareable link for each poll.
- **Vote on Polls:** Users can submit votes on available poll options.
- **Live Results:** Vote counts update automatically across connected clients without refreshing.
- **Redis Pub/Sub:** Redis broadcasts vote updates to connected WebSocket clients.
- **Caching:** Redis caches the polls list to reduce repeated database queries.
- **MongoDB Storage:** Polls and voting data are stored in MongoDB.
- **Poll Management:** Authenticated users can delete polls.

## Tech Stack

| Technology | Purpose |
|---|---|
| React | Frontend UI |
| Go | Backend programming language |
| Gin | REST API framework |
| MongoDB | Database |
| Redis | Caching and Pub/Sub |
| WebSocket | Real-time communication |
| JWT | Authentication |

## Project Structure

```text
GUVI-Live-Polling/
│
├── Backend/
│   ├── database/
│   │   ├── mongodb.go
│   │   ├── redis.go
│   │   └── models/
│   │       └── poll.go
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── poll_controller.go
│   │   └── websocket.go
│   ├── main.go
│   ├── go.mod
│   └── .env.example
│
├── Frontend/
│   ├── public/
│   ├── src/
│   │   ├── components/
│   │   │   ├── Login.jsx
│   │   │   └── Signup.jsx
│   │   └── App.jsx
│   └── package.json
│
└── README.md
```

## Prerequisites

Make sure you have installed:

- Go
- Node.js and npm
- MongoDB (local or Atlas)
- Redis (local or cloud-hosted)

## Environment Variables

Create a `.env` file inside the `Backend` directory.

```env
MONGO_URI=your_mongodb_connection_string
REDIS_URL=your_redis_connection_url
JWT_SECRET=your_secret_key
```

Never commit your actual `.env` file or expose database credentials and JWT secrets.

## Backend Setup

Navigate to the backend directory:

```bash
cd Backend
```

Install dependencies:

```bash
go mod tidy
```

Start the backend server:

```bash
go run .
```

The backend server runs at:

```text
http://localhost:8080
```

## Frontend Setup

Open another terminal and navigate to the frontend directory:

```bash
cd Frontend
```

Install dependencies:

```bash
npm install
```

Start the React development server:

```bash
npm start
```

Open the application:

```text
http://localhost:3000
```

## API Endpoints

Base URL: `http://localhost:8080`

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| POST | `/api/auth/signup` | Register a user | No |
| POST | `/api/auth/login` | Login a user | No |
| GET | `/api/polls` | Get all polls | No |
| GET | `/api/polls/:id` | Get a specific poll | No |
| POST | `/api/polls` | Create a poll | Yes |
| POST | `/api/polls/:id/vote` | Submit a vote | No |
| DELETE | `/api/polls/:id` | Delete a poll | Yes |
| GET | `/ws` | WebSocket connection | No |

Protected endpoints require a JWT token in the Authorization header:

```text
Authorization: Bearer YOUR_JWT_TOKEN
```

## Real-Time Architecture

The application uses WebSocket and Redis Pub/Sub to deliver live voting updates.

1. A user submits a vote through the REST API.
2. The Go backend updates the poll data in MongoDB.
3. The backend publishes the updated poll event to the Redis `poll_updates` channel.
4. The Redis subscriber receives the published event.
5. The WebSocket hub broadcasts the event to connected clients.
6. React updates the poll results automatically without requiring a page refresh.

Redis also caches the polls list to reduce repeated database queries. The cache is invalidated when poll data changes.

## How to Use

1. Open the application.
2. Create an account or log in.
3. Create a poll with a question and at least two options.
4. Copy and share the generated poll link.
5. Open the shared link and cast a vote.
6. View live voting results as votes are submitted.

## Key Technical Decisions

- **Go with Gin:** Used to build lightweight REST APIs and handle backend operations.
- **MongoDB:** Used for persistent storage of polls and voting information.
- **Redis:** Used for caching and Pub/Sub-based real-time event distribution.
- **WebSocket:** Keeps clients connected so voting updates can be delivered instantly.
- **JWT:** Protects poll creation and deletion endpoints.
- **React:** Provides a responsive interface and updates poll results dynamically.

## Future Improvements

- Prevent duplicate voting.
- Add poll expiration and scheduling.
- Add poll ownership and authorization checks.
- Improve WebSocket connection recovery.
- Add automated backend and frontend tests.

## Author

**Jaswant Singh**

B.Tech – Computer Science and Engineering (AI/ML)

GitHub: https://github.com/jaswanttyagi