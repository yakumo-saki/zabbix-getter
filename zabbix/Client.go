package zabbix

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	version "github.com/hashicorp/go-version"
	"github.com/yakumo-saki/zabbix-getter/ylog"
)

type Client struct {
	VersionString string // expected "7.0.0" after init()
	Url           string
	User          string
	Password      string

	//
	Token string
}

const NOT_INIT = "NOT_INITIALIZED"

func NewClient(url string, user string, password string) *Client {
	c := new(Client)
	c.Url = url
	c.User = user
	c.Password = password

	c.Token = NOT_INIT
	c.VersionString = NOT_INIT

	return c
}

// Initialize
func (c *Client) Init() error {
	var logger = ylog.GetLogger()

	ver, err := c.GetZabbixVersion()
	if err != nil {
		return &ZabbixError{Msg: "Could not get Zabbix version: " + err.Error(), Err: err}
	}

	logger.D("Got zabbix version: " + ver)
	c.VersionString = ver
	return nil
}

// Logout from zabbix
func (c *Client) Logout() error {
	var logger = ylog.GetLogger()
	jsonStr, err := marshalAPIRequest("user.logout", []interface{}{}, c.Token, 9999)
	if err != nil {
		return &ZabbixError{Msg: "Error while creating API request. (user.logout)", Err: err}
	}
	logger.T("Sending", redactJSONSecrets([]byte(jsonStr), false))

	req, _ := http.NewRequest("POST", c.Url, bytes.NewBuffer([]byte(jsonStr)))
	req.Header.Set("Content-Type", "application/json")

	client := new(http.Client)
	resp, err := client.Do(req)
	if err != nil {
		return &ZabbixError{Msg: "Error while API request. (user.logout)", Err: err}
	}

	// expected result
	// {"jsonrpc": "2.0", "result": true, "id": 9999 }
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response", redactJSONSecrets(byteArray, false))

	// parse JSON
	var decode_data logoutResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		return err
	}

	if !decode_data.Result {
		return fmt.Errorf("zabbix response is false at (user.logout)")
	}
	return nil
}

func (c *Client) IsBefore54() bool {
	if !c.IsInitialized() {
		panic("not intiialized!")
	}
	comparison, err := compareVersions(c.VersionString, "5.4.0")
	if err != nil {
		ylog.GetLogger().W("Could not parse Zabbix version: ", c.VersionString)
		return false
	}
	return comparison < 0
}

func (c *Client) IsAfter70() bool {
	if !c.IsInitialized() {
		panic("not intiialized!")
	}
	comparison, err := compareVersions(c.VersionString, "7.0.0")
	if err != nil {
		ylog.GetLogger().W("Could not parse Zabbix version: ", c.VersionString)
		return false
	}
	return comparison >= 0
}

func compareVersions(left string, right string) (int, error) {
	leftVersion, err := version.NewVersion(left)
	if err != nil {
		return 0, err
	}
	rightVersion, err := version.NewVersion(right)
	if err != nil {
		return 0, err
	}
	return leftVersion.Core().Compare(rightVersion.Core()), nil
}

func (c *Client) IsInitialized() bool {
	var logger = ylog.GetLogger()

	if c.VersionString == NOT_INIT {
		logger.T("Not initialized: " + c.VersionString)
		return false
	}

	return true
}
