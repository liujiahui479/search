#!/usr/bin/env bash

# 同时向 plutus-adserver 和 plutus-adserver-tower 发送请求

if [ -z "$1" ]; then
    echo "Usage: $1 <request_id>"
fi

# if [ -z "$2" ]; then
#     echo "Usage: $2 <box_id>"
# fi

request_id=$1
box_id=$2

if
    ./bin/plutus -r script/plutus/config-cli/req_zone"$request_id".json
#   & go run business/plutus/service-cli/main.go -t plutus-adserver-service--box-"$box_id" -r business/plutus/config-cli/req_zone"$request_id".json >server_zone"$request_id".json
then
    :
else
    echo "Request $request_id failed"
fi
