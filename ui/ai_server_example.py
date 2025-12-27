#!/usr/bin/env python3
"""
Пример сервера модуля ИИ для определения пола цыплят
Слушает на TCP сокете и отправляет результаты классификации
"""

import socket
import json
import logging
import argparse
import random
import threading
import time
from pathlib import Path

# Конфигурирование логирования
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


class ChickGenderAIServer:
    """Сервер ИИ модуля для определения пола цыплят"""
    
    def __init__(self, host='0.0.0.0', port=5000, push=False, push_interval=8):
        """
        Инициализация сервера
        
        Args:
            host (str): IP адрес для прослушивания
            port (int): Порт для прослушивания
        """
        self.host = host
        self.port = port
        self.server_socket = None
        self.is_running = False
        self.push = push
        self.push_interval = max(1, int(push_interval))
    
    def start(self):
        """Запуск сервера"""
        try:
            self.server_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            self.server_socket.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            self.server_socket.bind((self.host, self.port))
            self.server_socket.listen(5)
            self.is_running = True
            
            logger.info(f"Сервер ИИ запущен на {self.host}:{self.port}")
            logger.info("Ожидание подключений...")
            
            while self.is_running:
                try:
                    client_socket, client_address = self.server_socket.accept()
                    logger.info(f"Новое подключение от {client_address}")
                    self.handle_client(client_socket, client_address)
                except KeyboardInterrupt:
                    logger.info("Сервер остановлен пользователем")
                    break
                except Exception as e:
                    logger.error(f"Ошибка при обработке соединения: {e}")
                    
        except Exception as e:
            logger.error(f"Ошибка запуска сервера: {e}")
        finally:
            self.stop()
    
    def handle_client(self, client_socket, client_address):
        """
        Обработка клиента с поддержкой push-режима.
        """
        stop_event = threading.Event()
        push_thread = None

        def push_loop():
            while not stop_event.is_set():
                gender = random.choice(["male", "female"])
                probability = random.uniform(0.5, 1.0)
                msg = f"GENDER:{gender} PROB:{probability:.4f}\n"
                try:
                    client_socket.sendall(msg.encode('utf-8'))
                    logger.info(f"[PUSH] {msg.strip()} → {client_address}")
                except Exception as e:
                    logger.debug(f"push send error: {e}")
                    break
                time.sleep(self.push_interval)

        try:
            # Запускаем push, если включен
            if self.push:
                push_thread = threading.Thread(target=push_loop, daemon=True)
                push_thread.start()

            client_socket.settimeout(1.0)
            while True:
                try:
                    data = client_socket.recv(1024)
                except socket.timeout:
                    # нет данных — продолжаем слушать
                    continue

                if not data:
                    break

                text = data.decode('utf-8').strip()
                logger.debug(f"Получены данные: {text}")

                if text.startswith("IMAGE:"):
                    image_path = text[6:]
                    gender, probability = self.classify_image(image_path)
                    response = f"GENDER:{gender} PROB:{probability:.4f}\n"
                    client_socket.sendall(response.encode('utf-8'))
                    logger.info(f"Результат: {gender} ({probability:.2%}) для {image_path}")
                else:
                    error_response = "ERROR: Unknown command\n"
                    client_socket.sendall(error_response.encode('utf-8'))
        except Exception as e:
            logger.error(f"Ошибка при обработке клиента {client_address}: {e}")
        finally:
            stop_event.set()
            if push_thread:
                try:
                    push_thread.join(timeout=1.0)
                except Exception:
                    pass
            client_socket.close()
            logger.info(f"Соединение с {client_address} закрыто")
    
    def classify_image(self, image_path):
    
        if not Path(image_path).exists():
            logger.warning(f"Файл не найден: {image_path}")

        genders = ["male", "female"]
        gender = random.choice(genders)
        probability = random.uniform(0.5, 1.0)
        
        logger.debug(f"Классификация (заглушка): {gender} {probability:.4f}")
        
        return gender, probability
    
    def stop(self):
        self.is_running = False
        if self.server_socket:
            self.server_socket.close()
            logger.info("Сервер остановлен")


def main():
    parser = argparse.ArgumentParser(
        description='Сервер ИИ модуля для определения пола цыплят'
    )
    parser.add_argument(
        '--host',
        default='0.0.0.0',
        help='IP адрес для прослушивания (по умолчанию: 0.0.0.0)'
    )
    parser.add_argument(
        '--port',
        type=int,
        default=5000,
        help='Порт для прослушивания (по умолчанию: 5000)'
    )
    parser.add_argument(
        '--debug',
        action='store_true',
        help='Включить режим отладки'
    )
    parser.add_argument(
        '--push',
        action='store_true',
        help='Включить режим периодической отправки псевдо-данных'
    )
    parser.add_argument(
        '--push-interval',
        type=int,
        default=8,
        help='Интервал отправки псевдо-данных в секундах (по умолчанию: 8)'
    )
    
    args = parser.parse_args()
    
    if args.debug:
        logging.getLogger().setLevel(logging.DEBUG)
    
    server = ChickGenderAIServer(host=args.host, port=args.port, push=args.push, push_interval=args.push_interval)
    
    try:
        server.start()
    except KeyboardInterrupt:
        logger.info("Сервер остановлен пользователем")
        server.stop()


if __name__ == '__main__':
    main()
