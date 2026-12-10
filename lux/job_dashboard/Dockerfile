FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /jobdashboard .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /jobdashboard /jobdashboard
EXPOSE 8080
ENTRYPOINT ["/jobdashboard"]
