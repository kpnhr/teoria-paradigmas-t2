package rosetta.dominio;

import rosetta.json.ValorJson;

/** Resposta do programa no formato do contrato de saída (seção 3 do enunciado). */
public interface Relatorio {

    ValorJson paraJson();
}
