import { AuthGuard } from "@/components/auth/AuthGuard";
import { GanttView } from "@/components/gantt/GanttView";

export default function GanttPage() {
  return (
    <AuthGuard>
      <GanttView />
    </AuthGuard>
  );
}
