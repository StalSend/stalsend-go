// Package stalsend is the official server-side Go client for StalSend.
package stalsend

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct { APIKey, BaseURL string; HTTP *http.Client }
type Email struct { To string `json:"to"`; Subject string `json:"subject"`; Text string `json:"text,omitempty"`; HTML string `json:"html,omitempty"`; Attachments []map[string]string `json:"attachments,omitempty"`; InlineImages []map[string]string `json:"inlineImages,omitempty"` }
type BatchItem struct { Email; IdempotencyKey string `json:"idempotencyKey"` }
type Log struct { ID string `json:"id"`; To string `json:"to"`; Subject string `json:"subject"`; Status string `json:"status"`; CreatedAt time.Time `json:"createdAt"`; UpdatedAt *time.Time `json:"updatedAt"` }
type LogsPage struct { Data []Log `json:"data"`; HasMore bool `json:"hasMore"`; NextCursor *string `json:"nextCursor"` }
type APIError struct { Status int; Code string; RetryAfter int }
func (e *APIError) Error() string { return fmt.Sprintf("StalSend API error %d: %s", e.Status, e.Code) }

func New(apiKey string) *Client { return &Client{APIKey: strings.TrimSpace(apiKey), BaseURL: "https://api.stalsend.com/api/v1", HTTP: &http.Client{Timeout: 15*time.Second}} }
func key() (string,error) { b:=make([]byte,24); if _,e:=rand.Read(b); e!=nil{return "",e}; return hex.EncodeToString(b),nil }
func (c *Client) Send(m Email, idem string) (map[string]any,error) { if idem=="" { var e error; idem,e=key(); if e!=nil{return nil,e} }; return c.do("POST","/email/send",m,map[string]string{"Idempotency-Key":idem}) }
func (c *Client) SendBatch(items []BatchItem) (map[string]any,error) { if len(items)<1||len(items)>100{return nil,fmt.Errorf("batch requires 1..100 messages")}; for i:=range items { if items[i].IdempotencyKey=="" { k,e:=key(); if e!=nil{return nil,e}; items[i].IdempotencyKey=k } }; return c.do("POST","/email/batch",map[string]any{"messages":items},nil) }
func (c *Client) Usage() (map[string]any,error) { return c.do("GET","/usage",nil,nil) }
func (c *Client) EmailLogs(limit int,cursor,status,q string) (LogsPage,error) { if limit==0 {limit=50}; p:=url.Values{}; p.Set("limit",strconv.Itoa(limit)); if cursor!=""{p.Set("cursor",cursor)}; if status!=""{p.Set("status",status)}; if q!=""{p.Set("q",q)}; var out LogsPage; err:=c.doInto("GET","/email/logs?"+p.Encode(),nil,nil,&out); return out,err }
func (c *Client) do(method,path string,body any,headers map[string]string)(map[string]any,error){var out map[string]any; err:=c.doInto(method,path,body,headers,&out); return out,err}
func (c *Client) doInto(method,path string,body any,headers map[string]string,out any) error { if strings.TrimSpace(c.APIKey)==""{return fmt.Errorf("StalSend API key is required")}; var data []byte; var err error; if body!=nil{data,err=json.Marshal(body);if err!=nil{return err}}; req,err:=http.NewRequest(method,strings.TrimRight(c.BaseURL,"/")+path,bytes.NewReader(data));if err!=nil{return err}; req.Header.Set("Authorization","Bearer "+c.APIKey);req.Header.Set("Accept","application/json");if body!=nil{req.Header.Set("Content-Type","application/json")};for k,v:=range headers{req.Header.Set(k,v)}; resp,err:=c.HTTP.Do(req);if err!=nil{return err};defer resp.Body.Close(); raw,err:=io.ReadAll(resp.Body);if err!=nil{return err};if resp.StatusCode==204{return nil};if resp.StatusCode<200||resp.StatusCode>=300{var p struct{Error string `json:"error"`};_ = json.Unmarshal(raw,&p); retry,_:=strconv.Atoi(resp.Header.Get("Retry-After"));return &APIError{resp.StatusCode,p.Error,retry}};return json.Unmarshal(raw,out) }
