"""Como executar cada uma das três implementações. Usado por testar.py e por medicao/."""

import os
import subprocess
import sys
from pathlib import Path
from typing import Callable, Dict, List, NamedTuple, Optional

RAIZ = Path(__file__).resolve().parent
DADOS = RAIZ / "dados"

# (nome do caso, matriz, histórico). A oferta é sempre oferta.json.
CASOS = (
    ("caso1", "matriz.json", "historico.json"),
    ("caso2", "caso2_ciclo.json", "historico.json"),
    ("caso3", "matriz.json", "caso3_historico_vazio.json"),
    ("caso4", "matriz.json", "caso4_historico_completo.json"),
    ("caso5", "matriz.json", "caso5_teto_reduzido.json"),
)


class Implementacao(NamedTuple):
    nome: str
    rotulo: str
    artefato: Path  # o que precisa existir (gerado por `make build`)
    comando: Callable[[str, str, str], List[str]]  # (matriz, oferta, histórico) -> comando

    def ausente(self) -> Optional[str]:
        if self.artefato.exists():
            return None
        return f"{self.artefato.name} não encontrado: rode `make build` na raiz do projeto."

    def executar(
        self, matriz: Path, oferta: Path, historico: Path,
        env_extra: Optional[Dict[str, str]] = None, timeout: int = 900,
    ) -> subprocess.CompletedProcess:
        env = dict(os.environ)
        env.pop("T2_BENCH", None)  # só entra se for pedido explicitamente
        env.update(env_extra or {})
        return subprocess.run(
            self.comando(str(matriz), str(oferta), str(historico)),
            capture_output=True, text=True, encoding="utf-8", errors="replace",
            env=env, timeout=timeout, check=False,
        )


_EXE_GO = RAIZ / ("imperativo.exe" if os.name == "nt" else "imperativo")

IMPLEMENTACOES = (
    Implementacao(
        "imperativo", "Imperativo (Go)", _EXE_GO,
        lambda m, o, h: [str(_EXE_GO), "--matriz", m, "--historico", h, "--ofertas", o],
    ),
    Implementacao(
        "funcional", "Funcional (Python)", RAIZ / "funcional-python" / "main.py",
        lambda m, o, h: [sys.executable, str(RAIZ / "funcional-python" / "main.py"), m, o, h],
    ),
    Implementacao(
        "oo", "OO (Java)", RAIZ / "oop.jar",
        lambda m, o, h: ["java", "-jar", str(RAIZ / "oop.jar"), m, o, h],
    ),
)
