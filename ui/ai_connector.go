package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

// AIConnector управляет подключением к Python-модулю ИИ
type AIConnector struct {
	ip           string
	port         int
	conn         net.Conn
	isActive     bool
	listenerConn net.Conn
}

// NewAIConnector создаёт новый коннектор
func NewAIConnector(ip string, port int) *AIConnector {
	return &AIConnector{
		ip:       ip,
		port:     port,
		isActive: false,
	}
}

// Connect подключается к серверу ИИ
func (ac *AIConnector) Connect() error {
	addr := net.JoinHostPort(ac.ip, fmt.Sprintf("%d", ac.port))
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("ошибка подключения к %s: %w", addr, err)
	}

	ac.conn = conn
	ac.isActive = true
	return nil
}

// Disconnect отключается от сервера
func (ac *AIConnector) Disconnect() error {
	if ac.conn != nil {
		ac.isActive = false
		return ac.conn.Close()
	}
	return nil
}

// SendImage отправляет изображение на ИИ модуль
// Возвращает пол и вероятность
func (ac *AIConnector) SendImage(imagePath string) (string, float64, error) {
	if !ac.isActive {
		return "", 0, fmt.Errorf("соединение неактивно")
	}

	// Здесь должен быть реальный протокол отправки изображения

	fmt.Fprintf(ac.conn, "IMAGE:%s\n", imagePath)

	buffer := make([]byte, 256)
	n, err := ac.conn.Read(buffer)
	if err != nil {
		return "", 0, fmt.Errorf("ошибка получения ответа: %w", err)
	}

	// (формат: "GENDER:male PROB:0.95")
	response := string(buffer[:n])
	var gender string
	var probability float64
	fmt.Sscanf(response, "GENDER:%s PROB:%f", &gender, &probability)

	return gender, probability, nil
}

// IsConnected возвращает статус соединения
func (ac *AIConnector) IsConnected() bool {
	return ac.isActive
}

// ListenPush открывает отдельное соединение и слушает push-сообщения
// Формат: "GENDER:<male|female> PROB:<prob>\n". Вызывает onMsg на каждое сообщение.
func (ac *AIConnector) ListenPush(onMsg func(string, float64), stop <-chan struct{}) error {
	addr := net.JoinHostPort(ac.ip, fmt.Sprintf("%d", ac.port))
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("ошибка подключения для push к %s: %w", addr, err)
	}
	ac.listenerConn = conn

	go func() {
		defer conn.Close()
		r := bufio.NewReader(conn)
		for {
			select {
			case <-stop:
				return
			default:
			}
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var gender string
			var prob float64
			// ожидаем формат GENDER:xxx PROB:yyy
			_, _ = fmt.Sscanf(line, "GENDER:%s PROB:%f", &gender, &prob)
			if gender != "" && prob > 0 {
				onMsg(gender, prob)
			}
		}
	}()

	return nil
}

// StopListener завершает push соединение
func (ac *AIConnector) StopListener() {
	if ac.listenerConn != nil {
		_ = ac.listenerConn.Close()
		ac.listenerConn = nil
	}
}
