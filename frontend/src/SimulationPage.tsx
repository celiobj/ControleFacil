import { useState } from "react";

const currency = (value: number) =>
  value.toLocaleString("pt-BR", { style: "currency", currency: "BRL" });
const percent = (value: number) => `${value.toFixed(1).replace(".", ",")}%`;
const numberValue = (value: string) => Number(value.replace(",", ".")) || 0;

type SimulationPageProps = {
  initialMarketValue?: number;
  initialPurchaseValue?: number;
  launchedExpenses?: number;
};

export default function SimulationPage({
  initialMarketValue,
  initialPurchaseValue,
  launchedExpenses,
}: SimulationPageProps = {}) {
  const prefilled = initialPurchaseValue !== undefined;
  const [marketValue, setMarketValue] = useState(
    String(initialMarketValue ?? (prefilled ? 0 : 160000)),
  );
  const [purchaseValue, setPurchaseValue] = useState(
    String(initialPurchaseValue ?? 87228.13),
  );
  const [expensePercent, setExpensePercent] = useState(
    prefilled
      ? String(
          initialPurchaseValue
            ? Number((((launchedExpenses ?? 0) / initialPurchaseValue) * 100).toFixed(2))
            : 0,
        )
      : "50",
  );
  const market = numberValue(marketValue);
  const purchase = numberValue(purchaseValue);
  const expenses = (purchase * numberValue(expensePercent)) / 100;
  const totalInvestment = purchase + expenses;
  const profit = market - totalInvestment;
  const margin = market ? (profit / market) * 100 : 0;
  const roi = totalInvestment ? (profit / totalInvestment) * 100 : 0;
  const discount = market ? ((market - purchase) / market) * 100 : 0;
  const scenarios = [
    { name: "Conservador", factor: 90 },
    { name: "Base", factor: 100 },
    { name: "Otimista", factor: 110 },
  ];
  const updateNumber = (setter: (value: string) => void, value: string) =>
    setter(value.replace(/[^0-9,.-]/g, ""));
  return (
    <main className="simulation-page">
      <div className="section-heading simulation-heading">
        <div>
          <p className="eyebrow">ANÁLISE DO INVESTIMENTO</p>
          <h2>Simulação de lucro</h2>
          <p className="muted">
            Ajuste os valores para estimar o retorno e comparar cenários de venda.
          </p>
        </div>
      </div>
      <div className="simulation-grid">
        <section className="panel simulation-card input-card">
          <div className="panel-title"><h3>Dados da simulação</h3></div>
          <div className="form-grid simulation-form">
          <label>
            Valor de mercado / venda estimada
            <input
              className="simulation-input"
              value={marketValue}
              onChange={(event) =>
                updateNumber(setMarketValue, event.target.value)
              }
              inputMode="decimal"
              aria-label="Valor de mercado ou venda estimada"
            />
          </label>
          <label>
            Valor de compra
            <input
              className="simulation-input"
              value={purchaseValue}
              onChange={(event) =>
                updateNumber(setPurchaseValue, event.target.value)
              }
              inputMode="decimal"
              aria-label="Valor de compra"
            />
          </label>
          <label>
            Estimativa de gastos (%)
            <input
              className="simulation-input"
              value={expensePercent}
              onChange={(event) =>
                updateNumber(setExpensePercent, event.target.value)
              }
              inputMode="decimal"
              aria-label="Estimativa de gastos em percentual"
            />
          </label>
          </div>
        </section>
        <section className="panel simulation-card scenario-card">
          <div className="panel-title"><h3>Cenários de venda</h3></div>
          <div className="table-panel simulation-table"><table>
            <thead><tr><th>Cenário</th><th>% do mercado</th><th>Venda estimada</th><th>Lucro estimado</th></tr></thead>
            <tbody>
          {scenarios.map((scenario) => {
            const sale = (market * scenario.factor) / 100;
            const result = sale - totalInvestment;
            return (
              <tr key={scenario.name}>
                <td>{scenario.name}</td>
                <td>{scenario.factor}%</td>
                <td>{currency(sale)}</td>
                <td><strong className={result >= 0 ? "profit" : "loss"}>{currency(result)}</strong></td>
              </tr>
            );
          })}
            </tbody>
          </table></div>
        </section>
        <section className="panel simulation-card result-card">
          <div className="panel-title"><h3>Resultados estimados</h3></div>
          <div>
            <span>Gastos estimados (R$)</span>
            <strong>{currency(expenses)}</strong>
          </div>
          <div>
            <span>Investimento total</span>
            <strong>{currency(totalInvestment)}</strong>
          </div>
          <div className="highlight" aria-live="polite">
            <span>Lucro estimado</span>
            <strong>{currency(profit)}</strong>
          </div>
          <div>
            <span>Margem sobre a venda</span>
            <strong>{percent(margin)}</strong>
          </div>
          <div>
            <span>Retorno sobre o investimento</span>
            <strong>{percent(roi)}</strong>
          </div>
          <div>
            <span>Desconto da compra vs. mercado</span>
            <strong>{percent(discount)}</strong>
          </div>
        </section>
        <section className="panel simulation-card guide-card">
          <div className="panel-title"><h3>Como usar</h3></div>
          <ol>
            <li>Informe o valor de mercado esperado para a venda.</li>
            <li>Digite o valor de compra do imóvel no leilão.</li>
            <li>Informe o percentual estimado de gastos sobre a compra.</li>
            <li>
              Consulte o lucro, as margens e os cenários calculados
              automaticamente.
            </li>
          </ol>
          <p className={profit >= 0 ? "decision-good" : "decision-bad"}>
            {profit >= 0
              ? "Esta simulação indica potencial de lucro."
              : "Esta simulação indica potencial de prejuízo."}
          </p>
        </section>
      </div>
    </main>
  );
}
