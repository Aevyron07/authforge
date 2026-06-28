FROM golang

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod tidy

COPY . .

RUN go build -o authforge .

EXPOSE 8080

CMD [ "./authforge" ]

