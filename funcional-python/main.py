import json 
import sys
from dados import ler_matriz, ler_oferta, ler_historico_e_teto
from calculos import obter_liberadas, obter_bloqueadas
from grade import encontrar_maiores_grades
from validacao import detectar_ciclo
from typing import Dict, FrozenSet, Tuple
from modelos import Disciplina, OfertaDisciplina
from pathlib import Path

def _pasta_dados() -> Path:
    aqui = Path(__file__).resolve().parent
    candidatas = (aqui / "dados", aqui.parent / "dados")
    existentes = tuple(
        filter(lambda pasta: pasta.is_dir(), candidatas))
    return existentes[0] if existentes else candidatas[0]

def _bloqueio_para_json(bloqueio) -> dict:
    codigo, faltam = bloqueio
    return {"codigo": codigo, "faltam": list(faltam)}

def montar_saida(matriz, oferta, historico, teto) -> dict:
    ciclo = detectar_ciclo(matriz)
    if ciclo is not None:
        return {
            "ciclo": list(ciclo),
            "liberadas": None,
            "bloqueadas": None,
            "grades_maximas": None,
        }

    liberadas = obter_liberadas(matriz, oferta, historico)
    bloqueadas = obter_bloqueadas(matriz, oferta, historico)
    grades = encontrar_maiores_grades(liberadas, matriz, oferta, teto)

    return {
        "ciclo": None,
        "liberadas": list(liberadas),
        "bloqueadas": list(map(_bloqueio_para_json, bloqueadas)),
        "grades_maximas": list(map(list, grades)),
    }

def main() -> None:
    pasta = _pasta_dados()
    caminho_matriz = sys.argv[1] if len(sys.argv) > 1 else str(pasta / "matriz.json")
    caminho_oferta = sys.argv[2] if len(sys.argv) > 2 else str(pasta / "oferta.json")
    caminho_historico = sys.argv[3] if len(sys.argv) > 3 else str(pasta / "historico.json")

    matriz = ler_matriz(caminho_matriz)
    oferta = ler_oferta(caminho_oferta)
    historico, teto = ler_historico_e_teto(caminho_historico)

    saida = montar_saida(matriz, oferta, historico, teto)
    print(json.dumps(saida, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    main()
