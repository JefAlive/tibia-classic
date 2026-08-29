# tibia-client-patch.py

input_file = "client/Tibia.exe"
output_file = "client/Tibia_patched.exe"

# Use o IP do seu WSL (ou 127.0.0.1 se for conectar via localhost)
target_ip = b"172.28.128.169"

domains = [
    "tibia1.cipsoft.com",
    "tibia2.cipsoft.com",
    "server.tibia.com",
    "server2.tibia.com",
]

with open(input_file, "rb") as f:
  data = f.read()

print("--- Patcheando Endereços IP (Mantendo RSA Oficial) ---")
for d in domains:
  orig = d.encode("latin1")
  if orig in data:
    replacement = target_ip.ljust(len(orig), b"\x00")
    data = data.replace(orig, replacement)
    print(f"[OK] Substituído: {d} -> {target_ip.decode('latin1')}")
  else:
    print(f"[!] Domínio não encontrado: {d}")

with open(output_file, "wb") as f:
  f.write(data)

print(f"\nArquivo gerado: {output_file}")