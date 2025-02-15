#docker build -t 192.168.0.226/feishuwg/fscloud:codeversioner . --no-cache
#docker push 192.168.0.226/feishuwg/fscloud:codeversioner




FROM golang:1.23 AS buildx

WORKDIR /go
COPY . codeversioner
WORKDIR /go/codeversioner
RUN go env -w GOPROXY=http://192.168.0.227:8081/repository/goproxy/ && \
    go mod download && \
	 go env -w CGO_ENABLED=0 && go env -w GO111MODULE=on
RUN go build -ldflags "-s -w" -a -o /go/codeversioner/codeversioner .



FROM alpine:3.18
WORKDIR /
RUN sed -i 's@https://dl-cdn.alpinelinux.org/alpine@http://192.168.0.227:3142/alpine@g' /etc/apk/repositories && \
    apk add --no-cache  curl jq --repository http://mirrors.ustc.edu.cn/alpine/edge/testing

#时间时区
RUN apk add --no-cache tzdata && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone \
    && apk del tzdata
##健康检查
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
CMD pgrep codeversioner || exit 1

COPY --from=buildx /go/codeversioner/codeversioner /
EXPOSE 8090
CMD ["./codeversioner"]
