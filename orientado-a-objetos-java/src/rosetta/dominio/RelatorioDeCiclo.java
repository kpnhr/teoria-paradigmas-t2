package rosetta.dominio;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import rosetta.json.JsonLista;
import rosetta.json.JsonLiteral;
import rosetta.json.JsonObjeto;
import rosetta.json.ValorJson;

/** Matriz inválida: só o ciclo é informado. */
public final class RelatorioDeCiclo implements Relatorio {

    private final List<String> ciclo;

    RelatorioDeCiclo(List<String> ciclo) {
        this.ciclo = List.copyOf(ciclo);
    }

    @Override
    public ValorJson paraJson() {
        Map<String, ValorJson> campos = new LinkedHashMap<>();
        campos.put("ciclo", JsonLista.deTextos(ciclo));
        campos.put("liberadas", JsonLiteral.NULO);
        campos.put("bloqueadas", JsonLiteral.NULO);
        campos.put("grades_maximas", JsonLiteral.NULO);
        return new JsonObjeto(campos);
    }
}
