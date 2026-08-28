import { SetupWizard } from "@/components/setup/Wizard";

export default function SetupPage() {
  return (
    <div className="flex min-h-[calc(100vh-80px)] items-center justify-center p-4">
      <SetupWizard />
    </div>
  );
}
