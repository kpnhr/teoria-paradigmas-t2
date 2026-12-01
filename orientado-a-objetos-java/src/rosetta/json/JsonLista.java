package rosetta.json;

import java.util.Collection;
import java.util.List;
import java.util.stream.Collectors;

public final class JsonLista extends ValorJson {

    private final List<ValorJson> itens;

    public JsonLista(Collection<? extends ValorJson> itens) {
        this.itens = List.copyOf(itens);
    }

    public static JsonLista deTextos(Collection<String> textos) {
        return new JsonLista(textos.stream().map(JsonTexto::new).toList());
    }

    @Override
    public List<ValorJson> itens() {
        return itens;
    }

    @Override
    public String serializar() {
        return itens.stream().map(ValorJson::serializar).collect(Collectors.joining(",", "[", "]"));
    }
}
