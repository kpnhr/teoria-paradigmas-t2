package rosetta.dominio;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import rosetta.json.JsonLista;
import rosetta.json.JsonObjeto;
import rosetta.json.JsonTexto;
import rosetta.json.ValorJson;

/** Por que uma disciplina da oferta não pode ser cursada. */
public final class Bloqueio {

    private final String codigo;
    private final List<String> faltam;

    Bloqueio(String codigo, List<String> faltam) {
        this.codigo = codigo;
        this.faltam = List.copyOf(faltam);
    }

    ValorJson paraJson() {
        Map<String, ValorJson> campos = new LinkedHashMap<>();
        campos.put("codigo", new JsonTexto(codigo));
        campos.put("faltam", JsonLista.deTextos(faltam));
        return new JsonObjeto(campos);
    }
}
