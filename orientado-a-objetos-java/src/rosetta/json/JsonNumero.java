package rosetta.json;

import java.math.BigDecimal;

public final class JsonNumero extends ValorJson {

    private final BigDecimal valor;

    public JsonNumero(BigDecimal valor) {
        this.valor = valor;
    }

    /** Lança ArithmeticException se o número tiver parte fracionária ou não couber em int. */
    @Override
    public int inteiro() {
        return valor.intValueExact();
    }

    @Override
    public String serializar() {
        return valor.toString();
    }
}
