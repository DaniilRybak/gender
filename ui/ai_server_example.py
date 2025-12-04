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
from pathlib import Path

# Конфигурирование логирования
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


class ChickGenderAIServer:
    """Сервер ИИ модуля для определения пола цыплят"""
    
    def __init__(self, host='0.0.0.0', port=5000):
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
        Обработка клиента
        
        Args:
            client_socket: TCP сокет клиента
            client_address: Адрес клиента
        """
        try:
            while True:
                # Получаем данные от клиента
                data = client_socket.recv(1024).decode('utf-8').strip()
                
                if not data:
                    break
                
                logger.debug(f"Получены данные: {data}")
                
                # Парсим протокол: IMAGE:/path/to/image.jpg
                if data.startswith("IMAGE:"):
                    image_path = data[6:]  # Убираем префикс "IMAGE:"
                    
                    # Получаем результат классификации
                    gender, probability = self.classify_image(image_path)
                    
                    # Отправляем ответ клиенту
                    response = f"GENDER:{gender} PROB:{probability:.4f}\n"
                    client_socket.send(response.encode('utf-8'))
                    logger.info(f"Результат: {gender} ({probability:.2%}) для {image_path}")
                
                else:
                    # Неизвестная команда
                    error_response = "ERROR: Unknown command\n"
                    client_socket.send(error_response.encode('utf-8'))
                    
        except Exception as e:
            logger.error(f"Ошибка при обработке клиента {client_address}: {e}")
        finally:
            client_socket.close()
            logger.info(f"Соединение с {client_address} закрыто")
    
    def classify_image(self, image_path):
        """
        Классификация изображения
        
        ВНИМАНИЕ: Это заглушка! В реальной версии здесь должен быть:
        - Загрузка модели нейронной сети (TensorFlow, PyTorch и т.д.)
        - Обработка изображения (resize, normalization и т.д.)
        - Вывод через модель и получение результата
        
        Args:
            image_path (str): Путь к изображению
            
        Returns:
            tuple: (пол, вероятность)
        """
        
        # Проверяем, существует ли файл (для заглушки)
        if not Path(image_path).exists():
            logger.warning(f"Файл не найден: {image_path}")
            # Для заглушки возвращаем случайный результат
        
        # ЗАГЛУШКА: Случайная генерация результата
        # В реальной версии здесь должна быть реальная нейросеть
        genders = ["male", "female"]
        gender = random.choice(genders)
        probability = random.uniform(0.5, 1.0)
        
        logger.debug(f"Классификация (заглушка): {gender} {probability:.4f}")
        
        return gender, probability
    
    def stop(self):
        """Остановка сервера"""
        self.is_running = False
        if self.server_socket:
            self.server_socket.close()
            logger.info("Сервер остановлен")


def main():
    """Главная функция"""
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
    
    args = parser.parse_args()
    
    if args.debug:
        logging.getLogger().setLevel(logging.DEBUG)
    
    server = ChickGenderAIServer(host=args.host, port=args.port)
    
    try:
        server.start()
    except KeyboardInterrupt:
        logger.info("Сервер остановлен пользователем")
        server.stop()


if __name__ == '__main__':
    main()
