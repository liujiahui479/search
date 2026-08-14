package cmd

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/tzone"
	api "git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/zrec/zag-driver/pkg/framework/constant"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

func NewAdServerClientCommand() *cobra.Command {
	h := &handler{}
	cmd := cobra.Command{
		Use:   "adserver-cli",
		Short: "The client of plutus Advertising delivery service.",
		Run:   h.Run,
	}

	cmd.Flags().StringVarP(&h.service, "service", "s", "AssignerPlutusService", "service")
	cmd.Flags().StringVarP(&h.target, "target", "t", "localhost:5534", "target")
	cmd.Flags().DurationVarP(&h.timeout, "timeout", "i", time.Minute, "timeout")
	cmd.Flags().StringVarP(&h.request, "request", "r", "config/adserver-cli/req_zone21.json", `Request body file path
Format: ${FILE_NAME}.${DATA_EXCHANGE_FORMAT}.${DATA_ENCODING_FORMAT}
Optional DATA_EXCHANGE_FORMAT: json
Optional DATA_ENCODING_FORMAT: base64, hex, txt
e.g. config/adserver-cli/req_zone21.json`)

	return &cmd
}

type handler struct {
	service string
	target  string
	timeout time.Duration
	request string
}

func (c *handler) Run(cmd *cobra.Command, args []string) {
	file, err := os.Open(c.request)
	if err != nil {
		log.Err(err).Str("request", c.request).Msg("open request file")
		return
	}
	defer file.Close()

	request, err := parseParam(c.request)
	if err != nil {
		log.Err(err).Str("request", c.request).Msg("parse request")
		return
	}

	memberIDs := []string{}
	clientIDs := []string{}

	if len(memberIDs) > 0 {
		request.UserID = &memberIDs[rand.Intn(len(memberIDs))]
	}
	if len(clientIDs) > 0 {
		request.Info["UDID"] = clientIDs[rand.Intn(len(clientIDs))]
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	ctx = context.WithValue(ctx, constant.TraceIdKey, request.PvID)

	var tZoneClient *tzone.Client
	if hostPort := strings.Split(c.target, ":"); len(hostPort) == 2 {
		tZoneClient = tzone.NewClient(c.service,
			tzone.Timeout(c.timeout),
			tzone.HostPort(hostPort[0], hostPort[1]))
	} else {
		tZoneClient = tzone.NewClient(c.service,
			tzone.TargetName(c.target),
			tzone.Timeout(c.timeout))
	}

	if tZoneClient == nil {
		log.Err(errors.New("tZone Client is nil")).Msg("tzone Client init failed")
		return
	}

	client := api.NewAssignerAdengineServiceClient(tZoneClient)

	resp, err := client.GetAds(ctx, request)
	if err != nil {
		log.Err(err).Msg("get ads")
		return
	}

	fmt.Println(StructureToJSONString(resp))

}

const (
	DataExchangeFormatJSON = "json"
)

const (
	DataEncodingFormatBase64    = "base64"
	DataEncodingFormatHex       = "hex"
	DataEncodingFormatPlaintext = "txt"
)

func parseParam(path string) (*api.Request, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var reader io.Reader = file

	param := api.Request{}

	parts := strings.Split(filepath.Base(path), ".")
	for i := len(parts) - 1; i >= 1; i-- {
		switch ext := parts[i]; ext {
		case DataEncodingFormatPlaintext:
		case DataEncodingFormatBase64:
			reader = base64.NewDecoder(base64.StdEncoding, reader)
		case DataEncodingFormatHex:
			reader = hex.NewDecoder(reader)
		case DataExchangeFormatJSON:
			if err = json.NewDecoder(reader).Decode(&param); err != nil {
				return nil, fmt.Errorf("unmarshal JSON: %w", err)
			}
		default:
			return nil, fmt.Errorf("unsupported format: %s", ext)
		}
	}

	return &param, nil
}

func StructureToJSONString(structure interface{}) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(structure); err != nil {
		return err.Error()
	}
	return buffer.String()
}
