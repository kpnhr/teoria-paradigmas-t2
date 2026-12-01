package rosetta.json;

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.stream.Collectors;

public final class JsonObjeto extends ValorJson {

    private final Map<String, ValorJson> campos;

    /** Preserva a ordem de inserção das chaves na saída. */
    public JsonObjeto(Map<String, ValorJson> campos) {
        this.campos = Collections.unmodifiableMap(new LinkedHashMap<>(campos));
    }

    @Override
    public ValorJson campo(String nome) {
        ValorJson valor = campos.get(nome);
        if (valor == null) {
            throw new IllegalArgumentException("JSON inválido: campo obrigatório ausente: \"" + nome + "\"");
        }
        return valor;
    }

    @Override
    public String serializar() {
        return campos.entrySet().stream()
                .map(e -> new JsonTexto(e.getKey()).serializar() + ":" + e.getValue().serializar())
                .collect(Collectors.joining(",", "{", "}"));
    }
}
