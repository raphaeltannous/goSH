FROM golang:1.26.5-trixie

WORKDIR /app

COPY . .

RUN go mod download

RUN CGO_ENABLED=0 go build -o /goSH ./cmd/goSH

CMD ["/goSH"]
