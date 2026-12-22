# Calculator

A two-input calculator built with React and TypeScript, with a Go API that handles the arithmetic. It supports addition, subtraction, multiplication, and division, including negative numbers and decimals.

## Run locally

Install Go 1.23 or newer and Node.js 22.12 or newer with npm. Run the following commands in two terminals from the repository root.

**Backend**

~~~sh
cd backend
go run ./cmd/calculator
~~~

The API listens on `127.0.0.1:8080` by default.

**Frontend**

~~~sh
cd frontend
npm ci
npm run dev
~~~

Open [the calculator](http://localhost:5173). Vite proxies requests from `/api` to the Go service. Press Enter or select Calculate to submit. To try the production build locally, keep Go running and use `npm run build` followed by `npm run preview`. For deployment, serve `frontend/dist` and proxy `/api` to Go on the same origin.

## REST API

`POST /api/calculate` accepts `add`, `subtract`, `multiply`, and `divide`. Supply exactly two JSON numbers in order. A successful request returns HTTP 200 with `{"result":5}`.

~~~sh
curl -i --json '{"operation":"divide","operands":[10,2]}' http://127.0.0.1:8080/api/calculate
~~~

An invalid request returns HTTP 400 with a stable `code` and an `error` message for display. This example returns `{"code":"division_by_zero","error":"division by zero is undefined"}`. Other invalid requests return `invalid_request`. Non-POST requests return HTTP 405 with `method_not_allowed` and `Allow: POST`.

~~~sh
curl -i --json '{"operation":"divide","operands":[10,0]}' http://127.0.0.1:8080/api/calculate
~~~

Use `Invoke-RestMethod` to send the same request from PowerShell.

~~~powershell
Invoke-RestMethod -Uri http://127.0.0.1:8080/api/calculate -Method Post -ContentType 'application/json' -Body '{"operation":"divide","operands":[10,2]}'
~~~

## Tests and coverage

Run the frontend checks from `frontend/`. The HTML report is `frontend/coverage/index.html`.

~~~sh
npm ci
npm test
npm run coverage
npm run build
~~~

Run the backend checks from `backend/`. The last command generates `backend/coverage.html`.

~~~sh
go test ./...
go vet ./...
go test '-coverprofile=coverage.out' ./...
go tool cover '-func=coverage.out'
go tool cover '-html=coverage.out' -o coverage.html
~~~

| Scope | Statement coverage | Branch coverage |
| --- | ---: | ---: |
| React component and API client | 98.07% | 90% |
| Go backend, including the server entry point | 89.5% | — |
| Go arithmetic and HTTP handler packages | 100% | — |

## QA walkthrough

The [HTTP regression test](backend/internal/api/api_test.go) sends `0`, `-0`, and `0.0` as divisors. It checks HTTP 400 and the same `division_by_zero` code for each, then verifies that a valid request still succeeds on the same handler. Another test covers malformed JSON, extra operands, and numeric overflow.

The [UI tests](frontend/src/App.test.tsx) cover keyboard submission, focus on the invalid field, and retry after a network failure. GitHub Actions runs coverage, Go vet, and the production frontend build on each push and pull request.

## Design decisions

- The API performs every calculation. React validates input early, then sends a single typed request and displays the returned result or error.
- The Go service separates the arithmetic, HTTP handler, and server startup. It uses the standard library and keeps no persistent state.
- The API accepts one JSON object per request with a 4 KiB body limit. It rejects null and nonnumeric operands.
- Arithmetic uses IEEE 754 binary64. Results can show rounding artifacts such as `0.1 + 0.2 = 0.30000000000000004`. The API rejects non-finite inputs and results. The UI accepts a decimal point and optional scientific notation.
- The assignment's four required operations define the implemented scope.
