FROM golang:1.24.4-alpine3.22

RUN go install github.com/go-task/task/v3/cmd/task@v3.43.3

COPY Taskfile.yml .

RUN task dev-tools:install

WORKDIR /app

CMD [ "echo", "This image is used to run tools" ]
