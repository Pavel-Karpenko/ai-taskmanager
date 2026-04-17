"use client";

import { useState } from "react";
import { format, isPast, parseISO } from "date-fns";
import {
  Pencil, Trash2, Sparkles, CalendarDays, Tag, ChevronDown,
} from "lucide-react";
import type { Task } from "@/lib/types";
import { LLMActions } from "@/components/llm/LLMActions";
import clsx from "clsx";

const PRIORITY_LABEL: Record<string, string> = {
  low: "Low", medium: "Medium", high: "High",
};
const STATUS_LABEL: Record<string, string> = {
  pending: "Pending", in_progress: "In Progress", done: "Done",
};

interface Props {
  task: Task;
  onEdit: (task: Task) => void;
  onDelete: (id: string) => void;
  onTaskUpdate: () => void;
}

export function TaskCard({ task, onEdit, onDelete, onTaskUpdate }: Props) {
  const [showLLM, setShowLLM] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const isOverdue =
    task.due_date &&
    task.status !== "done" &&
    isPast(parseISO(task.due_date));

  return (
    <div className={clsx("card p-4 flex flex-col gap-3 transition-shadow hover:shadow-md", {
      "border-red-200 bg-red-50/30": isOverdue,
    })}>
      {/* Header */}
      <div className="flex items-start justify-between gap-2">
        <div className="flex-1 min-w-0">
          <h3 className="font-medium text-gray-900 truncate">{task.title}</h3>
          {task.description && (
            <p className="text-sm text-gray-500 mt-0.5 line-clamp-2">
              {task.description}
            </p>
          )}
        </div>
        <div className="flex items-center gap-1 shrink-0">
          <button
            onClick={() => onEdit(task)}
            className="btn-ghost p-1.5"
            aria-label="Edit"
          >
            <Pencil className="w-3.5 h-3.5" />
          </button>
          {confirmDelete ? (
            <>
              <button
                onClick={() => onDelete(task.id)}
                className="btn-danger text-xs px-2 py-1"
              >
                Confirm
              </button>
              <button
                onClick={() => setConfirmDelete(false)}
                className="btn-secondary text-xs px-2 py-1"
              >
                Cancel
              </button>
            </>
          ) : (
            <button
              onClick={() => setConfirmDelete(true)}
              className="btn-ghost p-1.5 text-red-500 hover:text-red-700 hover:bg-red-50"
              aria-label="Delete"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {/* Badges */}
      <div className="flex flex-wrap gap-1.5 items-center">
        <span className={`badge-${task.priority}`}>
          {PRIORITY_LABEL[task.priority]}
        </span>
        <span className={`badge-${task.status}`}>
          {STATUS_LABEL[task.status]}
        </span>
        {task.category && (
          <span className="badge bg-purple-100 text-purple-700 gap-1">
            <Tag className="w-3 h-3" />
            {task.category}
          </span>
        )}
        {task.due_date && (
          <span className={clsx("badge gap-1", isOverdue
            ? "bg-red-100 text-red-700"
            : "bg-gray-100 text-gray-600"
          )}>
            <CalendarDays className="w-3 h-3" />
            {format(parseISO(task.due_date), "MMM d, yyyy")}
            {isOverdue && " · overdue"}
          </span>
        )}
      </div>

      {/* AI Actions toggle */}
      <button
        onClick={() => setShowLLM(!showLLM)}
        className="btn-ghost text-xs text-indigo-600 hover:text-indigo-800 hover:bg-indigo-50 self-start gap-1"
      >
        <Sparkles className="w-3.5 h-3.5" />
        AI Assistant
        <ChevronDown className={clsx("w-3.5 h-3.5 transition-transform", showLLM && "rotate-180")} />
      </button>

      {showLLM && (
        <LLMActions task={task} onTaskUpdate={onTaskUpdate} />
      )}
    </div>
  );
}
