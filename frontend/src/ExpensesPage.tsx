import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, canWrite, Property } from "./api";

type Partner = { id: string; name: string; company?: string };
const expenseCategories = [
  "ITBI",
  "CARTORIO",
  "ADVOGADO",
  "CONDOMINIO",
  "IPTU",
  "REFORMA",
  "LIMPEZA",
  "ENERGIA",
  "AGUA",
  "FINANCIAMENTO",
  "TAXAS",
  "OUTROS",
];
const initialForm = {
  propertyId: "",
  propertySearch: "",
  category: "OUTROS",
  status: "PENDENTE",
  financialCategory: "",
  renovationId: "",
  contractor: "",
  contractorPartnerId: "",
  description: "",
  amount: "",
  date: new Date().toISOString().slice(0, 10),
  notes: "",
};

export default function ExpensesPage() {
  const writable = canWrite();
  const queryClient = useQueryClient();
  const [form, setForm] = useState(initialForm);
  const [feedback, setFeedback] = useState("");
  const { data: propertiesData, isError: propertiesError } = useQuery({
    queryKey: ["properties"],
    queryFn: async () => (await api.get("/properties?limit=100")).data,
  });
  const { data: contractors = [] } = useQuery<Partner[]>({
    queryKey: ["partners", "EMPREITEIRA"],
    queryFn: async () => (await api.get("/partners?type=EMPREITEIRA")).data,
  });
  const { data: renovations = [] } = useQuery({
    queryKey: ["renovations", form.propertyId],
    queryFn: async () =>
      (await api.get(`/renovations?propertyId=${form.propertyId}`)).data,
    enabled: Boolean(form.propertyId),
  });
  const { data: expenses = [], isLoading, isError: expensesError } = useQuery({
    queryKey: ["expenses"],
    queryFn: async () => (await api.get("/expenses")).data,
  });
  const properties: Property[] = (propertiesData?.data ?? []).filter(
    (property: Property) => property.status !== "CANCELADO",
  );
  const activePropertyIds = new Set(properties.map((property) => property.id));
  const visibleExpenses = expenses.filter((expense: any) =>
    activePropertyIds.has(expense.propertyId),
  );
  const mutation = useMutation({
    mutationFn: () => {
      const { propertySearch: _propertySearch, ...expense } = form;
      return api.post("/expenses", {
        ...expense,
        amount: Number(form.amount),
        financialCategory: form.financialCategory || undefined,
        renovationId: form.renovationId || undefined,
        contractor: form.category === "REFORMA" ? form.contractor : undefined,
        contractorPartnerId:
          form.category === "REFORMA" ? form.contractorPartnerId : undefined,
      });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["expenses"] });
      queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      setForm(initialForm);
      setFeedback("Despesa registrada com sucesso.");
    },
    onError: () => setFeedback("Não foi possível registrar a despesa."),
  });
  const removeMutation = useMutation({
    mutationFn: (id: string) => api.delete(`/expenses/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["expenses"] });
      queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      setFeedback("Despesa excluída.");
    },
    onError: () => setFeedback("Não foi possível excluir a despesa."),
  });
  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      api.patch(`/expenses/${id}/status`, { status }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["expenses"] });
      queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      queryClient.invalidateQueries({ queryKey: ["properties"] });
      queryClient.invalidateQueries({ queryKey: ["property"] });
      queryClient.invalidateQueries({ queryKey: ["property-v2"] });
      setFeedback("Status da despesa atualizado.");
    },
    onError: () => setFeedback("Não foi possível atualizar o status da despesa."),
  });
  const update = (field: string, value: string) =>
    setForm((current) => ({ ...current, [field]: value }));
  const selectProperty = (value: string) => {
    const selected = properties.find(
      (property) => `${property.code} · ${property.title}` === value,
    );
    setForm((current) => ({
      ...current,
      propertySearch: value,
      propertyId: selected?.id ?? "",
    }));
  };
  const submit = (event: React.FormEvent) => {
    event.preventDefault();
    if (!form.propertyId) {
      setFeedback("Selecione um imóvel cadastrado.");
      return;
    }
    if (
      form.category === "REFORMA" &&
      !form.contractorPartnerId
    ) {
      setFeedback("Selecione uma empreiteira cadastrada.");
      return;
    }
    setFeedback("");
    mutation.mutate();
  };

  if (propertiesError || expensesError) {
    return <p className="error" role="alert">Não foi possível carregar os imóveis e as despesas. Tente novamente.</p>;
  }

  return (
    <>
      <div className="section-heading">
        <div>
          <p className="eyebrow">CUSTOS DA OPERAÇÃO</p>
          <h1>Despesas</h1>
        </div>
      </div>
      {feedback && (
        <p className={feedback.startsWith("Despesa") ? "success" : "error"}>
          {feedback}
        </p>
      )}
      {writable && <form className="panel expense-form" onSubmit={submit}>
        <div className="panel-title">
          <h3>Registrar despesa</h3>
          <span>O custo será incluído no resultado do imóvel</span>
        </div>
        <div className="form-grid">
          <label>
            Imóvel *
            <input
              required
              list="expense-property-options"
              value={form.propertySearch}
              onChange={(event) => selectProperty(event.target.value)}
              placeholder="Pesquise um imóvel cadastrado"
            />
            <datalist id="expense-property-options">
              {properties.map((property) => (
                <option
                  value={`${property.code} · ${property.title}`}
                  key={property.id}
                >
                  {property.city} · {property.neighborhood}
                </option>
              ))}
            </datalist>
          </label>
          <label>
            Categoria *
            <select
              value={form.category}
              onChange={(event) => update("category", event.target.value)}
            >
              {expenseCategories.map((category) => (
                <option key={category}>{category}</option>
              ))}
            </select>
          </label>
          <label>
            Situação *
            <select
              value={form.status}
              onChange={(event) => update("status", event.target.value)}
            >
              <option value="PENDENTE">Pendente</option>
              <option value="EFETIVADA">Efetivada</option>
            </select>
          </label>
          <label>
            Grupo financeiro
            <select
              value={form.financialCategory}
              onChange={(event) => update("financialCategory", event.target.value)}
            >
              <option value="">Automático pela categoria</option>
              <option value="ACQUISITION">Aquisição</option>
              <option value="REGULARIZATION">Regularização</option>
              <option value="POSSESSION">Posse</option>
              <option value="RENOVATION">Reforma</option>
              <option value="OPERATIONAL">Operação</option>
              <option value="FINANCING">Financeiro</option>
              <option value="SALE">Venda</option>
              <option value="OTHER">Outros</option>
            </select>
          </label>
          {form.category === "REFORMA" && (
            <>
              <label>
                Reforma relacionada
                <select
                  value={form.renovationId}
                  onChange={(event) => update("renovationId", event.target.value)}
                >
                  <option value="">Sem vínculo</option>
                  {renovations.map((renovation: any) => (
                    <option key={renovation.id} value={renovation.id}>
                      {renovation.description}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Empreiteira *
                <select
                  required
                  value={form.contractorPartnerId}
                  onChange={(event) => {
                    const partner = contractors.find((item) => item.id === event.target.value);
                    update("contractorPartnerId", event.target.value);
                    update("contractor", partner?.name ?? "");
                  }}
                >
                  <option value="">Selecione uma empreiteira cadastrada</option>
                  {contractors.map((partner) => (
                    <option value={partner.id} key={partner.id}>
                      {partner.company || partner.name}
                    </option>
                  ))}
                </select>
              </label>
            </>
          )}
          <label>
            Descrição *
            <input
              required
              value={form.description}
              onChange={(event) => update("description", event.target.value)}
              placeholder="Ex.: taxa de cartório"
            />
          </label>
          <label>
            Valor *
            <input
              required
              min="0.01"
              step="0.01"
              type="number"
              value={form.amount}
              onChange={(event) => update("amount", event.target.value)}
            />
          </label>
          <label>
            Data *
            <input
              required
              type="date"
              value={form.date}
              onChange={(event) => update("date", event.target.value)}
            />
          </label>
          <label className="wide">
            Observações
            <textarea
              rows={2}
              value={form.notes}
              onChange={(event) => update("notes", event.target.value)}
            />
          </label>
        </div>
        <div className="form-actions">
          <button className="primary" disabled={mutation.isPending}>
            {mutation.isPending ? "Salvando..." : "Registrar despesa"}
          </button>
        </div>
      </form>}
      <div className="panel table-panel expense-list">
        <div className="panel-title">
          <h3>Despesas registradas</h3>
          <span>{visibleExpenses.length} lançamentos</span>
        </div>
        {isLoading ? (
          <p>Carregando despesas...</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Data</th>
                <th>Imóvel</th>
                <th>Categoria</th>
                <th>Grupo</th>
                <th>Descrição</th>
                <th>Empreiteira</th>
                <th>Valor</th>
                <th>Situação</th>
                <th>Ações</th>
              </tr>
            </thead>
            <tbody>
              {visibleExpenses.map((expense: any) => (
                <tr key={expense.id}>
                  <td>{new Date(expense.date).toLocaleDateString("pt-BR")}</td>
                  <td className="code">
                    {expense.property?.code ?? expense.propertyId}
                  </td>
                  <td>
                    <span className="tag">{expense.category}</span>
                  </td>
                  <td>{expense.financialCategory ?? "Automático"}</td>
                  <td>{expense.description}</td>
                  <td>{expense.contractor || "-"}</td>
                  <td>
                    <strong>
                      {Number(expense.amount).toLocaleString("pt-BR", {
                        style: "currency",
                        currency: "BRL",
                      })}
                    </strong>
                  </td>
                  <td>
                    {writable ? <select
                      aria-label={`Situação da despesa ${expense.description}`}
                      value={expense.status ?? "EFETIVADA"}
                      disabled={statusMutation.isPending}
                      onChange={(event) =>
                        statusMutation.mutate({
                          id: expense.id,
                          status: event.target.value,
                        })
                      }
                    >
                      <option value="PENDENTE">Pendente</option>
                      <option value="EFETIVADA">Efetivada</option>
                    </select> : (expense.status ?? "EFETIVADA")}
                  </td>
                  <td>
                    {writable && <button
                      className="secondary"
                      type="button"
                      disabled={removeMutation.isPending}
                      onClick={() => {
                        if (window.confirm("Excluir esta despesa?")) {
                          removeMutation.mutate(expense.id);
                        }
                      }}
                    >
                      Excluir
                    </button>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}
