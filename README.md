# Go Quotes API

A simple REST API written in Go that serves random programming quotes.
Includes a minimal HTML homepage, JSON endpoints, unit tests, and CI using GitHub Actions.

---

## ✨ Features

- Random programming quotes API
- JSON responses
- Simple HTML homepage
- API status endpoint
- Unit tests with `go test`
- Continuous Integration with GitHub Actions

---

## 📦 Requirements

- Go 1.21+

Check your Go version:

```bash
go version
```

## 🚀 Running the Server

Clone the repository:
```bash
git clone https://github.com/Kaveh-Goodarzi/Quotes-API.git
cd Quotes-API
```

---

**Run the server**:
```bash
go run main.go
```
**Server will start at**:
```bash
http://localhost:8080
```

---

## 🧪 Running Tests
```bash
go test -v
```

---

## 🗂 Project Structure
```
    Quotes-API/
    ├── .github/workflows/go.yml
    ├── main.go
    ├── main_test.go
    ├── go.mod
    └── README.md
```

---

## 🤖 CI

This project uses GitHub Actions to automatically run tests on every push and pull request