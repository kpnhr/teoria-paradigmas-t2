package rosetta.json;

public final class JsonTexto extends ValorJson {

    private final String valor;

    public JsonTexto(String valor) {
        this.valor = valor;
    }

    @Override
    public String texto() {
        return valor;
    }

    @Override
    public String serializar() {
        StringBuilder saida = new StringBuilder("\"");
        for (char c : valor.toCharArray()) {
            if (c == '"' || c == '\\') {
                saida.append('\\').append(c);
            } else if (c < 0x20) {
                saida.append(String.format("\\u%04x", (int) c));
            } else {
                saida.append(c);
            }
        }
        return saida.append('"').toString();
    }
}
