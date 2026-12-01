package rosetta.json;

/** Os literais null, true e false. */
public final class JsonLiteral extends ValorJson {

    public static final JsonLiteral NULO = new JsonLiteral("null");
    public static final JsonLiteral VERDADEIRO = new JsonLiteral("true");
    public static final JsonLiteral FALSO = new JsonLiteral("false");

    private final String literal;

    private JsonLiteral(String literal) {
        this.literal = literal;
    }

    @Override
    public String serializar() {
        return literal;
    }
}
