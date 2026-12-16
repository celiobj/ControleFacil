import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "react-router-dom";
import { api, canWrite } from "./api";

type Item = {
  id: string;
  phase: string;
  stage: string;
  task: string;
  responsible?: string;
  responsibleUserId?: string | null;
  responsibleUser?: { id: string; name: string } | null;
  dueDate?: string;
  status: string;
};
const statusLabel: Record<string, string> = {
  PENDENTE: "Não iniciado",
  EM_ANDAMENTO: "Em andamento",
  CONCLUIDO: "Concluído",
  NAO_APLICAVEL: "Não aplicável",
};
const emptyItem = {
  phase: "ANTES DO LANCE",
  stage: "",
  task: "",
  responsible: "",
  responsibleUserId: "",
  dueDate: "",
  notes: "",
};
export default function ChecklistPage() {
  const writable = canWrite();
  const { propertyId } = useParams();
  const client = useQueryClient();
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ["checklist", propertyId],
    queryFn: async () =>
      (await api.get(`/properties/${propertyId}/checklist`)).data,
  });
  const { data: users = [] } = useQuery<Array<{ id: string; name: string; active: boolean }>>({
    queryKey: ["users"],
    queryFn: async () => (await api.get("/users/assignees")).data,
  });
  const activeUsers = users.filter((user) => user.active);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState(emptyItem);
  const [feedback, setFeedback] = useState("");
  const update = useMutation({
    mutationFn: ({
      id,
      status,
      responsibleUserId,
    }: {
      id: string;
      status?: string;
      responsibleUserId?: string | null;
    }) => api.patch(`/checklist/items/${id}`, { status, responsibleUserId }),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: ["checklist", propertyId] }),
    onError: () => setFeedback("Não foi possível atualizar o item do checklist."),
  });
  const add = useMutation({
    mutationFn: () =>
      api.post(`/properties/${propertyId}/checklist/items`, {
        ...form,
        responsibleUserId: form.responsibleUserId || null,
      }),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["checklist", propertyId] });
      setForm(emptyItem);
      setOpen(false);
      setFeedback("Item adicionado ao checklist.");
    },
    onError: () => setFeedback("Não foi possível adicionar o item."),
  });
  const change = (field: string, value: string) =>
    setForm((current) => ({ ...current, [field]: value }));
  if (isLoading) return <p>Carregando checklist...</p>;
  if (isError) {
    return (
      <section className="panel">
        <p className="error" role="alert">Não foi possível carregar o checklist deste imóvel.</p>
        <button className="secondary" type="button" onClick={() => void refetch()}>
          Tentar novamente
        </button>
      </section>
    );
  }
  const items: Item[] = data?.items ?? [];
  return (
    <>
      <div className="section-heading">
        <div>
          <p className="eyebrow">CHECKLIST DO IMÓVEL</p>
          <h1>Acompanhamento</h1>
        </div>
        <div className="checklist-heading-actions">
          <span className="date-chip">
            {data?.progress?.percentage ?? 0}% concluído
          </span>
          {writable && <button
            className="primary small"
            onClick={() => {
              setOpen(true);
              setFeedback("");
            }}
          >
            + Novo item
          </button>}
        </div>
      </div>
      {feedback && (
        <p className={feedback.includes("adicionado") ? "success" : "error"}>
          {feedback}
        </p>
      )}
      {writable && open && (
        <form
          className="panel property-form"
          onSubmit={(event) => {
            event.preventDefault();
            add.mutate();
          }}
        >
          <div className="panel-title">
            <h3>Novo item do checklist</h3>
            <button
              type="button"
              className="close-button"
              onClick={() => setOpen(false)}
            >
              Fechar
            </button>
          </div>
          <div className="form-grid">
            <label>
              Fase *
              <select
                required
                value={form.phase}
                onChange={(event) => change("phase", event.target.value)}
              >
                <option>ANTES DO LANCE</option>
                <option>ARREMATAÇÃO</option>
                <option>PÓS-ARREMATAÇÃO</option>
                <option>POSSE</option>
                <option>REFORMA</option>
                <option>VENDA</option>
              </select>
            </label>
            <label>
              Etapa *
              <input
                required
                value={form.stage}
                onChange={(event) => change("stage", event.target.value)}
              />
            </label>
            <label className="wide">
              Tarefa / Verificação *
              <input
                required
                value={form.task}
                onChange={(event) => change("task", event.target.value)}
              />
            </label>
            <label>
              Responsável
              <input
                value={form.responsible}
                onChange={(event) => change("responsible", event.target.value)}
              />
            </label>
            <label>
              Atribuir a usuário
              <select
                value={form.responsibleUserId}
                onChange={(event) => change("responsibleUserId", event.target.value)}
              >
                <option value="">Sem usuário atribuído</option>
                {activeUsers.map((user) => (
                  <option key={user.id} value={user.id}>{user.name}</option>
                ))}
              </select>
            </label>
            <label>
              Prazo
              <input
                type="date"
                value={form.dueDate}
                onChange={(event) => change("dueDate", event.target.value)}
              />
            </label>
            <label className="wide">
              Observações
              <textarea
                rows={2}
                value={form.notes}
                onChange={(event) => change("notes", event.target.value)}
              />
            </label>
          </div>
          <div className="form-actions">
            <button
              type="button"
              className="secondary"
              onClick={() => setOpen(false)}
            >
              Cancelar
            </button>
            <button className="primary" disabled={add.isPending}>
              {add.isPending ? "Salvando..." : "Adicionar item"}
            </button>
          </div>
        </form>
      )}
      <div className="panel checklist-summary">
        <strong>
          {data?.progress?.completed ?? 0} de {data?.progress?.total ?? 0}
        </strong>
        <span> tarefas concluídas</span>
        <div className="progress-track">
          <div
            className="progress-value"
            style={{ width: `${data?.progress?.percentage ?? 0}%` }}
          />
        </div>
      </div>
      <div className="panel checklist-table">
        <table>
          <thead>
            <tr>
              <th>Fase</th>
              <th>Etapa</th>
              <th>Tarefa / Verificação</th>
              <th>Responsável</th>
              <th>Prazo</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {items.map((item) => (
              <tr key={item.id}>
                <td>
                  <span className="phase-tag">{item.phase}</span>
                </td>
                <td>{item.stage}</td>
                <td>
                  <strong>{item.task}</strong>
                </td>
                <td>
                  {item.responsibleUser?.name ?? item.responsible ?? "-"}
                  {writable && <select
                    aria-label={`Atribuir ${item.task}`}
                    value={item.responsibleUserId ?? ""}
                    onChange={(event) =>
                      update.mutate({
                        id: item.id,
                        responsibleUserId: event.target.value || null,
                      })
                    }
                  >
                    <option value="">Sem usuário atribuído</option>
                    {activeUsers.map((user) => (
                      <option key={user.id} value={user.id}>{user.name}</option>
                    ))}
                  </select>}
                </td>
                <td>
                  {item.dueDate
                    ? new Date(item.dueDate).toLocaleDateString("pt-BR")
                    : "-"}
                </td>
                <td>
                  {writable ? <select
                    className={`check-status status-${item.status}`}
                    value={item.status}
                    onChange={(event) =>
                      update.mutate({ id: item.id, status: event.target.value })
                    }
                  >
                    <option value="PENDENTE">{statusLabel.PENDENTE}</option>
                    <option value="EM_ANDAMENTO">
                      {statusLabel.EM_ANDAMENTO}
                    </option>
                    <option value="CONCLUIDO">{statusLabel.CONCLUIDO}</option>
                    <option value="NAO_APLICAVEL">
                      {statusLabel.NAO_APLICAVEL}
                    </option>
                  </select> : (statusLabel[item.status] ?? item.status)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
