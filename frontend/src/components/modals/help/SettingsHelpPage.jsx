import { Keyboard, RefreshCw, ScrollText, Settings } from "lucide-react";
import { QuestionAnswerBox } from "./QuestionAnswerBox.jsx";

export function SettingsHelpPage(locale, themeClasses) {
  const designs = {
    blue: {
      iconColor: "text-blue-500",
      borderClass: "border-blue-500/20 bg-blue-500/10",
    },
    amber: {
      iconColor: "text-amber-500",
      borderClass: "border-amber-500/20 bg-amber-500/10",
    },
    emerald: {
      iconColor: "text-emerald-500",
      borderClass: "border-emerald-500/20 bg-emerald-500/10",
    },
    purple: {
      iconColor: "text-purple-500",
      borderClass: "border-purple-500/20 bg-purple-500/10",
    },
  };

  const items = [
    { icon: Settings, design: designs.blue, qa: locale.Interface },
    { icon: RefreshCw, design: designs.amber, qa: locale.Updates },
    { icon: ScrollText, design: designs.emerald, qa: locale.Logs },
    { icon: Keyboard, design: designs.purple, qa: locale.Hotkeys },
  ];

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      {items.map(({ icon, design, qa }) => (
        <QuestionAnswerBox
          key={qa.Question}
          icon={icon}
          iconColor={design.iconColor}
          borderClass={design.borderClass}
          question={qa.Question}
          answer={qa.Answer}
          themeClasses={themeClasses}
        />
      ))}
    </div>
  );
}

export default SettingsHelpPage;
