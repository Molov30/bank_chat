FROM golang:1.26.1-alpine3.23

RUN go install github.com/go-task/task/v3/cmd/task@v3.43.3

COPY Taskfile.yml .

RUN task dev-tools:install

# TODO: delete after merge in main
COPY gen-types /go/bin

WORKDIR /app

CMD [ "echo", "This image is used to run tools" ]
