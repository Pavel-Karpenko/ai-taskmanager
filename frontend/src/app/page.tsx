import { AuthGuard } from "@/components/auth/AuthGuard";
import { TaskList } from "@/components/task/TaskList";

export default function Home() {
  return (
    <AuthGuard>
      <TaskList />
    </AuthGuard>
  );
}
