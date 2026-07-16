import { ToastProvider } from "./shared/ui";
import { TaskBoardPage } from "./features/tasks/components/task-board-page";

export function App() {
  return (
    <ToastProvider>
      <TaskBoardPage />
    </ToastProvider>
  );
}
