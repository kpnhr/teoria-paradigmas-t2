import json
from dados import ler_matriz, ler_oferta, ler_historico_e_teto
from calculos import obter_liberadas, obter_bloqueadas

matriz = ler_matriz("dados/matriz.json")
oferta = ler_oferta("dados/oferta.json")
with open("dados/saidas_esperadas.json", encoding="utf-8") as arq:
    esperado = json.load(arq)

casos = {
    "caso1": "dados/historico.json",
    "caso3": "dados/caso3_historico_vazio.json",
    "caso4": "dados/caso4_historico_completo.json",
    "caso5": "dados/caso5_teto_reduzido.json",
}

for nome, arquivo in casos.items():
    historico, teto = ler_historico_e_teto(arquivo)
    liberadas = list(obter_liberadas(matriz, oferta, historico))
    bloqueadas = [
        {"codigo": codigo, "faltam": list(faltam)}
        for codigo, faltam in obter_bloqueadas(matriz, oferta, historico)
    ]
    ok = (liberadas == esperado[nome]["liberadas"]
          and bloqueadas == esperado[nome]["bloqueadas"])
    print(nome, "OK" if ok else "DIVERGE")