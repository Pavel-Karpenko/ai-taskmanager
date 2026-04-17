"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Plus, BarChart3, GanttChart, Loader2, AlertCircle, LogOut } from "lucide-react";
import Link from "next/link";
import type { Task, TaskFilter, CreateTaskInput, UpdateTaskInput } from "@/lib/types";
import { api } from "@/lib/api";
import { TaskCard } from "./TaskCard";
import { TaskFilters } from "./TaskFilters";
import { TaskForm } from "./TaskForm";
import { WorkloadSummary } from "@/components/llm/WorkloadSummary";
import { useAuth } from "@/providers/AuthProvider";

export function TaskList() {
  const qc = useQueryClient();
  const { user, logout } = useAuth();
  const [filter, setFilter] = useState<TaskFilter>({});
  const [editingTask, setEditingTask] = useState<Task | null | "new">(null);
  const [showSummary, setShowSummary] = useState(false);

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["tasks", filter, user?.id],
    queryFn: () => api.tasks.list(filter),
  });

  const createMutation = useMutation({
    mutationFn: (input: CreateTaskInput) => api.tasks.create(input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateTaskInput }) =>
      api.tasks.update(id, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => api.tasks.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });


  const handleSubmit = async (input: CreateTaskInput | UpdateTaskInput) => {
    if (editingTask === "new") {
      await createMutation.mutateAsync(input as CreateTaskInput);
    } else if (editingTask) {
      await updateMutation.mutateAsync({
        id: editingTask.id,
        input: input as UpdateTaskInput,
      });
    }
  };

  const tasks = data?.tasks ?? [];

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 px-4 py-4 sticky top-0 z-10">
        <div className="max-w-4xl mx-auto flex items-center justify-between gap-4">
          <div>
            <h1 className="text-xl font-bold text-gray-900">AI Task Manager</h1>
            <p className="text-xs text-gray-500 mt-0.5">
              {data?.total ?? 0} task{data?.total !== 1 ? "s" : ""}
            </p>
          </div>
          <div className="flex items-center gap-2">
            {user && (
              <div className="hidden sm:flex items-center gap-2 mr-1">
                <span className="text-sm text-gray-600">{user.username}</span>
                {user.role === "superadmin" && (
                  <span className="text-xs bg-blue-100 text-blue-700 px-2 py-0.5 rounded-full font-medium">
                    admin
                  </span>
                )}
              </div>
            )}
            <Link href="/gantt" className="btn-secondary">
              <GanttChart className="w-4 h-4" />
              <span className="hidden sm:inline">Gantt</span>
            </Link>
            <button
              onClick={() => setShowSummary(true)}
              className="btn-secondary"
            >
              <BarChart3 className="w-4 h-4" />
              <span className="hidden sm:inline">AI Summary</span>
            </button>
            <button
              onClick={() => setEditingTask("new")}
              className="btn-primary"
            >
              <Plus className="w-4 h-4" />
              <span className="hidden sm:inline">New Task</span>
            </button>
            <button onClick={logout} className="btn-secondary" title="Logout">
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </header>

      <main className="max-w-4xl mx-auto p-4 space-y-4">
        {/* Filters */}
        <TaskFilters filter={filter} onChange={setFilter} />

        {/* Task list */}
        {isLoading ? (
          <div className="flex justify-center py-16 text-gray-400">
            <Loader2 className="w-6 h-6 animate-spin" />
          </div>
        ) : isError ? (
          <div className="flex flex-col items-center gap-2 py-16 text-red-500">
            <AlertCircle className="w-6 h-6" />
            <p className="text-sm">{(error as Error).message}</p>
          </div>
        ) : tasks.length === 0 ? (
          <div className="text-center py-16 text-gray-400">
            <p className="text-sm">
              {Object.values(filter).some(Boolean)
                ? "No tasks match your filters."
                : "No tasks yet. Create your first one!"}
            </p>
          </div>
        ) : (
          <div className="grid gap-3 sm:grid-cols-1">
            {tasks.map((task) => (
              <TaskCard
                key={task.id}
                task={task}
                onEdit={(t) => setEditingTask(t)}
                onDelete={(id) => deleteMutation.mutate(id)}
                onTaskUpdate={() => qc.invalidateQueries({ queryKey: ["tasks"] })}
              />
            ))}
          </div>
        )}
      </main>

      {/* Modals */}
      {editingTask && (
        <TaskForm
          task={editingTask === "new" ? undefined : editingTask}
          onSubmit={handleSubmit}
          onClose={() => setEditingTask(null)}
        />
      )}
      {showSummary && <WorkloadSummary onClose={() => setShowSummary(false)} />}
    </div>
  );
}
