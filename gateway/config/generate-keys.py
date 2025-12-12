#!/usr/bin/env python3
import os
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.backends import default_backend

# Текущая директория (config)
keyDir = Path(".")

# Генерируем RSA ключ (2048 бит)
print("Генерируем RSA ключ...")
private_key = rsa.generate_private_key(
    public_exponent=65537,
    key_size=2048,
    backend=default_backend()
)

# Сохраняем приватный ключ
private_key_path = keyDir / "jwt-private.pem"
print(f"Сохраняем приватный ключ: {private_key_path}")
with open(private_key_path, 'wb') as f:
    f.write(private_key.private_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PrivateFormat.PKCS8,
        encryption_algorithm=serialization.NoEncryption()
    ))

# Сохраняем публичный ключ
public_key_path = keyDir / "jwt-public.pem"
print(f"Сохраняем публичный ключ: {public_key_path}")
public_key = private_key.public_key()
with open(public_key_path, 'wb') as f:
    f.write(public_key.public_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PublicFormat.SubjectPublicKeyInfo
    ))

print("✅ Ключи успешно сгенерированы!")

