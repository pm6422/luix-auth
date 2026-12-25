import { useNavigate } from "react-router-dom";
import { BackButton, PageHeader, ThemeAppearancePicker } from "@luixtech/ui";

export function AppearancePage() {
  const navigate = useNavigate();

  return (
    <div className="space-y-6 max-w-2xl pb-8">
      <div className="space-y-3">
        <BackButton onClick={() => navigate(-1)} label="返回" />
        <PageHeader
          title="外观主题"
          description="切换管理控制台的深色、浅色或跟随系统模式。"
          showSeparator
        />
      </div>
      <ThemeAppearancePicker />
    </div>
  );
}
