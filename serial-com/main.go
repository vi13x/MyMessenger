package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.bug.st/serial"
)

var (
	port       = flag.String("port", getEnv("SERIAL_PORT", "COM1"), "Serial port name")
	baudRate   = flag.Int("baud", getEnvInt("BAUD_RATE", 9600), "Baud rate")
	readTimeout = flag.Duration("timeout", time.Duration(getEnvInt("READ_TIMEOUT", 1000))*time.Millisecond, "Read timeout")
	httpPort   = flag.String("http", ":8081", "HTTP server port")
)

type SerialConfig struct {
	Port       string `json:"port"`
	BaudRate   int    `json:"baud_rate"`
	ReadTimeout int   `json:"read_timeout_ms"`
}

type SerialData struct {
	Data      string    `json:"data"`
	Timestamp time.Time `json:"timestamp"`
}

var serialPort serial.Port

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}

func openSerialPort() error {
	mode := &serial.Mode{
		BaudRate: *baudRate,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	p, err := serial.Open(*port, mode)
	if err != nil {
		return fmt.Errorf("failed to open serial port %s: %v", *port, err)
	}

	serialPort = p
	log.Printf("Serial port %s opened successfully at %d baud", *port, *baudRate)
	return nil
}

func readSerialData() (string, error) {
	if serialPort == nil {
		return "", fmt.Errorf("serial port is not open")
	}

	buff := make([]byte, 128)
	n, err := serialPort.Read(buff)
	if err != nil {
		return "", err
	}

	return string(buff[:n]), nil
}

func writeSerialData(data string) error {
	if serialPort == nil {
		return fmt.Errorf("serial port is not open")
	}

	_, err := serialPort.Write([]byte(data))
	return err
}

func main() {
	flag.Parse()

	// Setup signal handling
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		if serialPort != nil {
			serialPort.Close()
		}
		os.Exit(0)
	}()

	// Open serial port
	if err := openSerialPort(); err != nil {
		log.Printf("Warning: Could not open serial port: %v", err)
		log.Println("Service will start but serial operations will fail")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(corsMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		status := "ok"
		if serialPort == nil {
			status = "serial_port_not_open"
		}
		c.JSON(http.StatusOK, gin.H{
			"status": status,
			"serial_port": *port,
		})
	})

	// Get serial configuration
	r.GET("/api/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, SerialConfig{
			Port:        *port,
			BaudRate:    *baudRate,
			ReadTimeout: int(readTimeout.Milliseconds()),
		})
	})

	// Read from serial port
	r.GET("/api/read", func(c *gin.Context) {
		if serialPort == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Serial port is not open",
			})
			return
		}

		data, err := readSerialData()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, SerialData{
			Data:      data,
			Timestamp: time.Now(),
		})
	})

	// Write to serial port
	r.POST("/api/write", func(c *gin.Context) {
		if serialPort == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Serial port is not open",
			})
			return
		}

		var req struct {
			Data string `json:"data" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := writeSerialData(req.Data); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Data written successfully",
			"data":    req.Data,
		})
	})

	// List available serial ports
	r.GET("/api/ports", func(c *gin.Context) {
		ports, err := serial.GetPortsList()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"ports": ports,
		})
	})

	log.Printf("Serial COM service starting on %s", *httpPort)
	log.Printf("Serial port: %s, Baud rate: %d", *port, *baudRate)
	
	if err := r.Run(*httpPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

