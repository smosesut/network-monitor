FROM golang:1.27-alpine AS builder

WORKDIR /POC

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o /Proof_Concept 

EXPOSE 8080

CMD ["/Proof_Concept"]