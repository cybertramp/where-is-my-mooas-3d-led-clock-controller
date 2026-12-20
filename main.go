package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const version = "v0.1"

//go:embed web/clock.html
var page []byte

//go:embed commands.json
var signals []byte

type result struct {
	OK        bool `json:"ok"`
	Completed bool `json:"completed"`
	Monitored bool `json:"monitored"`
}

type controller struct {
	broker, topic, logs string
	commands            map[string]json.RawMessage
	mu                  sync.Mutex
}

// Read only entries appended after this request. Zosung logs are optional.
func tail(dir string) *os.File {
	if dir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*", "log.log"))
	if len(files) == 0 {
		return nil
	}
	f, err := os.Open(files[len(files)-1])
	if err != nil {
		return nil
	}
	if _, err = f.Seek(0, io.SeekEnd); err != nil {
		f.Close()
		return nil
	}
	return f
}

func wait(t mqtt.Token) error {
	if !t.WaitTimeout(4 * time.Second) {
		return errors.New("MQTT timeout")
	}
	return t.Error()
}

func (c *controller) send(name string) (result, error) {
	payload, ok := c.commands[name]
	if !ok {
		return result{}, fmt.Errorf("unknown command %q", name)
	}
	if !c.mu.TryLock() {
		return result{}, errors.New("controller busy")
	}
	defer c.mu.Unlock()
	opts := mqtt.NewClientOptions().AddBroker(c.broker).SetClientID(fmt.Sprintf("mooas-%x", time.Now().UnixNano())).SetAutoReconnect(false).SetConnectTimeout(3 * time.Second)
	client := mqtt.NewClient(opts)
	if err := wait(client.Connect()); err != nil {
		return result{}, err
	}
	defer client.Disconnect(100)
	f := tail(c.logs)
	if f != nil {
		defer f.Close()
	}
	if err := wait(client.Publish(c.topic, 1, false, []byte(payload))); err != nil {
		return result{}, err
	}
	r := result{OK: true, Monitored: f != nil}
	if f == nil {
		return r, nil
	}
	var data []byte
	for i := 0; i < 45; i++ {
		time.Sleep(200 * time.Millisecond)
		chunk, err := io.ReadAll(f)
		if err != nil {
			break
		}
		data = append(data, chunk...)
		if bytes.Contains(data, []byte("IR transmission timed out")) {
			break
		}
		if bytes.Contains(data, []byte("zhc:zosung: Sending IR code completed.")) {
			r.Completed = true
			break
		}
	}
	return r, nil
}

func (c *controller) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("POST /command", func(w http.ResponseWriter, r *http.Request) {
		kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if kind != "application/json" {
			http.Error(w, "JSON required", 415)
			return
		}
		var req struct {
			Command string `json:"command"`
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil || json.Unmarshal(body, &req) != nil || c.commands[req.Command] == nil {
			http.Error(w, "invalid command", 400)
			return
		}
		res, err := c.send(req.Command)
		if err != nil {
			log.Print(err)
			http.Error(w, "send failed", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	return http.NewCrossOriginProtection().Handler(mux)
}

func main() {
	var c controller
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "mooas %s\nUsage: mooas [options]\n\nOptions:\n", version)
		flag.PrintDefaults()
	}
	web := flag.Bool("web", true, "serve the remote UI (-web=false for one command)")
	ip := flag.String("ip", "127.0.0.1", "web listen IP")
	port := flag.Int("port", 8766, "web port")
	command := flag.String("command", "", "power, display, alarm, timer, up, down, start_stop, clear, watch_full, long_up, long_down")
	flag.StringVar(&c.broker, "mqtt", "tcp://127.0.0.1:1883", "MQTT broker URL")
	flag.StringVar(&c.topic, "topic", "zigbee2mqtt/IR송수신기/set", "MQTT set topic")
	flag.StringVar(&c.logs, "logs", "../zigbee2mqtt-data/log", "Zigbee2MQTT log root (empty disables monitoring)")
	flag.Parse()
	if *showVersion {
		fmt.Println("mooas", version)
		return
	}
	if flag.NArg() != 0 || *web != (*command == "") {
		flag.Usage()
		os.Exit(2)
	}
	if err := json.Unmarshal(signals, &c.commands); err != nil {
		log.Fatal(err)
	}
	if !*web {
		res, err := c.send(*command)
		if err != nil {
			log.Fatal(err)
		}
		json.NewEncoder(os.Stdout).Encode(res)
		if res.Monitored && !res.Completed {
			os.Exit(1)
		}
		return
	}
	if net.ParseIP(*ip) == nil || *port < 1 || *port > 65535 {
		log.Fatal("invalid IP or port")
	}
	addr := net.JoinHostPort(*ip, strconv.Itoa(*port))
	server := http.Server{Addr: addr, Handler: c.handler(), ReadTimeout: 5 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Clock remote http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
