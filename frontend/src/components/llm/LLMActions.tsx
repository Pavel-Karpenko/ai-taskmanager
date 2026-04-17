"use client";

import { useState, useEffect } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2, Check, X, Tag, ListTree, Zap, Plus } from "lucide-react";
import type {
  Task, CategorySuggestion, DecomposeSuggestion, PrioritySuggestion, Priority,
} from "@/lib/types";
import { api } from "@/lib/api";

interface Props {
  task: Task;
  onTaskUpdate: () => void;
}

type ActionType = "categorize" | "decompose" | "priority" | null;

export function LLMActions({ task, onTaskUpdate }: Props) {
  const qc = useQueryClient();
  const [activeAction, setActiveAction] = useState<ActionType>(null);
  const [error, setError] = useState("");

  // Raw LLM results
  const [categorySuggestion, setCategorySuggestion] = useState<CategorySuggestion | null>(null);
  const [decomposeSuggestion, setDecomposeSuggestion] = useState<DecomposeSuggestion | null>(null);
  const [prioritySuggestion, setPrioritySuggestion] = useState<PrioritySuggestion | null>(null);

  // Editable states — pre-filled from LLM, user can modify before applying
  const [editedCategory, setEditedCategory] = useState("");
  const [editedSubtasks, setEditedSubtasks] = useState<string[]>([]);
  const [editedPriority, setEditedPriority] = useState<Priority>("medium");

  useEffect(() => {
    if (categorySuggestion) setEditedCategory(categorySuggestion.category);
  }, [categorySuggestion]);

  useEffect(() => {
    if (decomposeSuggestion) setEditedSubtasks([...decomposeSuggestion.subtasks]);
  }, [decomposeSuggestion]);

  useEffect(() => {
    if (prioritySuggestion) setEditedPriority(prioritySuggestion.priority);
  }, [prioritySuggestion]);

  const applyUpdate = useMutation({
    mutationFn: (input: Parameters<typeof api.tasks.update>[1]) =>
      api.tasks.update(task.id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["tasks"] });
      onTaskUpdate();
    },
  });

  const runAction = async (action: ActionType) => {
    setActiveAction(action);
    setError("");
    try {
      if (action === "categorize") {
        setCategorySuggestion(await api.llm.categorize(task.id));
      } else if (action === "decompose") {
        setDecomposeSuggestion(await api.llm.decompose(task.id));
      } else if (action === "priority") {
        setPrioritySuggestion(await api.llm.suggestPriority(task.id));
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "LLM error");
      setActiveAction(null);
    }
  };

  const dismiss = (type: ActionType) => {
    if (type === "categorize") setCategorySuggestion(null);
    if (type === "decompose") setDecomposeSuggestion(null);
    if (type === "priority") setPrioritySuggestion(null);
    setActiveAction(null);
  };

  const isLoading = (a: ActionType) =>
    activeAction === a &&
    !categorySuggestion && !decomposeSuggestion && !prioritySuggestion;

  return (
    <div className="border-t border-gray-100 pt-3 space-y-3">
      {/* Trigger buttons */}
      <div className="flex flex-wrap gap-2">
        <ActionButton
          icon={<Tag className="w-3.5 h-3.5" />}
          label="Categorize"
          loading={isLoading("categorize")}
          onClick={() => runAction("categorize")}
          disabled={activeAction !== null}
        />
        <ActionButton
          icon={<ListTree className="w-3.5 h-3.5" />}
          label="Decompose"
          loading={isLoading("decompose")}
          onClick={() => runAction("decompose")}
          disabled={activeAction !== null}
        />
        <ActionButton
          icon={<Zap className="w-3.5 h-3.5" />}
          label="Suggest priority"
          loading={isLoading("priority")}
          onClick={() => runAction("priority")}
          disabled={activeAction !== null}
        />
      </div>

      {error && (
        <p className="text-xs text-red-600 bg-red-50 rounded px-2 py-1">{error}</p>
      )}

      {/* US-3: Category — editable text input */}
      {categorySuggestion && (
        <SuggestionCard
          title="Category suggestion"
          reasoning={categorySuggestion.reasoning}
          onAccept={() => {
            applyUpdate.mutate({ category: editedCategory.trim() });
            dismiss("categorize");
          }}
          onDismiss={() => dismiss("categorize")}
          acceptDisabled={!editedCategory.trim()}
        >
          <input
            type="text"
            value={editedCategory}
            onChange={(e) => setEditedCategory(e.target.value)}
            className="input text-sm py-1"
            placeholder="Category name"
          />
        </SuggestionCard>
      )}

      {/* US-5: Priority — editable select */}
      {prioritySuggestion && (
        <SuggestionCard
          title="Priority suggestion"
          reasoning={prioritySuggestion.reasoning}
          onAccept={() => {
            applyUpdate.mutate({ priority: editedPriority });
            dismiss("priority");
          }}
          onDismiss={() => dismiss("priority")}
        >
          <select
            value={editedPriority}
            onChange={(e) => setEditedPriority(e.target.value as Priority)}
            className="select w-full text-sm"
          >
            <option value="low">Low</option>
            <option value="medium">Medium</option>
            <option value="high">High</option>
          </select>
        </SuggestionCard>
      )}

      {/* US-4: Decompose — editable list with add/remove */}
      {decomposeSuggestion && (
        <SuggestionCard
          title="Suggested subtasks"
          reasoning={decomposeSuggestion.reasoning}
          onAccept={() => {
            const valid = editedSubtasks.filter((s) => s.trim());
            if (valid.length === 0) return;
            const subtaskText = valid.map((s, i) => `${i + 1}. ${s}`).join("\n");
            // Strip any existing Subtasks block before appending the new one
            const baseDesc = (task.description ?? "").replace(/\n*Subtasks:\n[\s\S]*/i, "").trimEnd();
            const newDesc = baseDesc
              ? `${baseDesc}\n\nSubtasks:\n${subtaskText}`
              : `Subtasks:\n${subtaskText}`;
            applyUpdate.mutate({ description: newDesc });
            dismiss("decompose");
          }}
          onDismiss={() => dismiss("decompose")}
          acceptDisabled={editedSubtasks.filter((s) => s.trim()).length === 0}
        >
          <div className="space-y-1.5">
            {editedSubtasks.map((s, i) => (
              <div key={i} className="flex items-center gap-1.5">
                <span className="shrink-0 w-5 h-5 rounded-full bg-indigo-100 text-indigo-600 flex items-center justify-center text-xs font-medium">
                  {i + 1}
                </span>
                <input
                  type="text"
                  value={s}
                  onChange={(e) => {
                    const next = [...editedSubtasks];
                    next[i] = e.target.value;
                    setEditedSubtasks(next);
                  }}
                  className="input text-sm py-1 flex-1"
                  placeholder={`Subtask ${i + 1}`}
                />
                <button
                  onClick={() =>
                    setEditedSubtasks(editedSubtasks.filter((_, j) => j !== i))
                  }
                  className="btn-ghost p-1 text-red-400 hover:text-red-600"
                  aria-label="Remove subtask"
                >
                  <X className="w-3.5 h-3.5" />
                </button>
              </div>
            ))}
            <button
              onClick={() => setEditedSubtasks([...editedSubtasks, ""])}
              className="btn-ghost text-xs text-indigo-600 hover:text-indigo-800 gap-1 mt-0.5"
            >
              <Plus className="w-3 h-3" />
              Add subtask
            </button>
          </div>
        </SuggestionCard>
      )}
    </div>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function ActionButton({
  icon, label, loading, onClick, disabled,
}: {
  icon: React.ReactNode;
  label: string;
  loading: boolean;
  onClick: () => void;
  disabled: boolean;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      className="btn-ghost text-xs text-indigo-600 hover:text-indigo-800 hover:bg-indigo-50 disabled:opacity-50"
    >
      {loading ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : icon}
      {label}
    </button>
  );
}

function SuggestionCard({
  title, reasoning, children, onAccept, onDismiss, acceptDisabled = false,
}: {
  title: string;
  reasoning: string;
  children: React.ReactNode;
  onAccept: () => void;
  onDismiss: () => void;
  acceptDisabled?: boolean;
}) {
  return (
    <div className="rounded-lg bg-indigo-50 border border-indigo-100 p-3 space-y-2">
      <p className="text-xs font-semibold text-indigo-700 uppercase tracking-wide">
        {title}
      </p>

      {/* Editable content */}
      <div>{children}</div>

      {/* Reasoning (collapsed hint) */}
      {reasoning && (
        <p className="text-xs text-gray-500 italic leading-snug">{reasoning}</p>
      )}

      <div className="flex gap-2 pt-1">
        <button
          onClick={onAccept}
          disabled={acceptDisabled}
          className="btn-primary text-xs py-1 px-2.5 gap-1 disabled:opacity-40"
        >
          <Check className="w-3 h-3" />
          Apply
        </button>
        <button onClick={onDismiss} className="btn-secondary text-xs py-1 px-2.5 gap-1">
          <X className="w-3 h-3" />
          Dismiss
        </button>
      </div>
    </div>
  );
}
