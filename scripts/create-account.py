#!/usr/bin/env python3
import random
import re
import subprocess
import time


def main():
  print("========================================")
  print("      CRIADOR DE CONTAS - TIBIA 7.7     ")
  print("========================================")

  # 1. Account Number
  while True:
    acc_input = input("👉 Account Number (apenas números): ").strip()
    if acc_input.isdigit() and int(acc_input) > 0:
      account_nr = int(acc_input)
      break
    print("❌ Digite um número de conta válido!")

  # 2. Password
  while True:
    password = input("👉 Password: ").strip()
    if password:
      break
    print("❌ A senha não pode ficar em branco!")

  # 3. Character Name
  while True:
    charname = input("👉 Character Name: ").strip()
    if charname:
      break
    print("❌ O nome do personagem não pode ficar em branco!")

  # 4. Player ou GOD
  while True:
    tipo = (
        input("👉 É Player ou GOD? [1 = Player | 2 = GOD] (Padrão 1): ")
        .strip()
        .lower()
    )
    if tipo in ["", "1", "player", "p"]:
      userlevel = 0
      level = 1
      residence = "Rookgaard"
      tipo_desc = "Player (Userlevel 0)"
      break
    elif tipo in ["2", "god", "g", "admin"]:
      userlevel = 255
      level = 2
      residence = "Thais"
      tipo_desc = "GOD (Userlevel 255)"
      break
    print("❌ Opção inválida! Digite 1 para Player ou 2 para GOD.")

  # Dados automáticos para o banco
  clean_name = re.sub(r"[^a-zA-Z0-9]", "", charname.lower())
  email = f"{clean_name}_{account_nr}@tibia.local"[:30]
  account_id = random.randint(1000000, 9999998)
  now = int(time.time())

  sql = f"""
    INSERT INTO `users` (
        `login`, `email`, `passwd`, `creation_ts`, `last_ts`, 
        `userlevel`, `premium`, `premium_days`, `trial_premium`
    ) VALUES (
        {account_nr}, '{email}', '{password}', {now}, {now},
        {userlevel}, '1', 365, '0'
    );

    INSERT INTO `players` (
        `charname`, `account_id`, `account_nr`, `creation`, 
        `gender`, `online`, `vocation`, `level`, `residence`
    ) VALUES (
        '{charname}', {account_id}, {account_nr}, {now}, 
        1, 0, 'none', {level}, '{residence}'
    );
    """

  # Inserção no container MySQL do Docker
  cmd = [
      "docker",
      "compose",
      "exec",
      "-T",
      "database",
      "mysql",
      "-u",
      "root",
      "-proot",
      "otserv",
      "-e",
      sql,
  ]

  result = subprocess.run(cmd, capture_output=True, text=True)

  if result.returncode == 0:
    print("\n Conta e Personagem criados com sucesso!")
    print("----------------------------------------")
    print(f" Account:   {account_nr}")
    print(f" Password:  {password}")
    print(f" Character: {charname} (Lvl {level} 'none')")
    print(f" Permissão: {tipo_desc}")
    print(f" Premium:   Sim (365 dias)")
    print("----------------------------------------")
  else:
    print("\n❌ Erro no MySQL:")
    print(result.stderr)


if __name__ == "__main__":
  main()