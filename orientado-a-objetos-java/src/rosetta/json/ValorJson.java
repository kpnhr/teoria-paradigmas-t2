package rosetta.json;

import java.util.List;

/**
 * Um valor JSON. Cada tipo concreto responde apenas ao que faz sentido para ele;
 * as demais operações falham aqui, sem instanceof nem switch sobre tipo.
 */
public abstract class ValorJson {

    public abstract String serializar();

    public String texto() {
        throw tipoInesperado("texto");
    }

    public int inteiro() {
        throw tipoInesperado("número inteiro");
    }

    public List<ValorJson> itens() {
        throw tipoInesperado("lista");
    }

    public ValorJson campo(String nome) {
        throw tipoInesperado("objeto com o campo \"" + nome + "\"");
    }

    public final List<String> textos() {
        return itens().stream().map(ValorJson::texto).toList();
    }

    private IllegalArgumentException tipoInesperado(String esperado) {
        return new IllegalArgumentException("JSON inválido: esperado " + esperado + ", encontrado " + serializar());
    }
}
