from dados import ler_matriz, ler_oferta, ler_historico_e_teto
from calculos import mapa_disciplinas

# Carregando os dados dos arquivos JSON
matriz = ler_matriz("dados/matriz.json")
oferta = ler_oferta("dados/oferta.json")
historico, teto = ler_historico_e_teto("dados/historico.json")

# Criando o mapa de disciplinas
mapa = mapa_disciplinas(matriz)

from calculos import mapa_disciplinas

# Criando o mapa
mapa = mapa_disciplinas(matriz)

print("\n" + "=" * 50)
print("         TESTE DO MAPA DE DISCIPLINAS")
print("=" * 50)

for codigo, disciplina in mapa.items():
    print(f"\nCódigo: {codigo}")
    print(f"Nome: {disciplina.nome}")
    print(f"Carga horária: {disciplina.carga_horaria}h")
    print(f"Pré-requisitos: {disciplina.prerequisitos}")

print("\n" + "=" * 50)

# Testando uma busca específica
print("\nBUSCA POR CÓDIGO: CC0104")
print(mapa["CC0104"].nome)