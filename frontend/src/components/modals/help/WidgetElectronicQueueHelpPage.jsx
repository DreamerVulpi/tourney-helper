import {
  MapPin,
  Radio,
  Settings,
  Swords,
  Trophy,
  UserCog,
  Users,
} from "lucide-react";
import { QuestionAnswerBox } from "./QuestionAnswerBox.jsx";

export function WidgetElectronicQueueHelpPage(locale, themeClasses) {
  const howIsWorks = QuestionAnswerBox({
    icon: Settings,
    iconColor: "text-blue-500",
    borderClass: "border-blue-500/20 bg-blue-500/10",
    question: locale.HowIsWorks.Question,
    answer: locale.HowIsWorks.Answer,
    themeClasses,
  });

  const generalActions = QuestionAnswerBox({
    icon: UserCog,
    iconColor: "text-amber-500",
    borderClass: "border-amber-500/20 bg-amber-500/10",
    question: locale.GeneralActions.Question,
    answer: locale.GeneralActions.Answer,
    themeClasses,
  });

  const online = QuestionAnswerBox({
    icon: Radio,
    iconColor: "text-cyan-500",
    borderClass: "border-cyan-500/20 bg-cyan-500/10",
    question: locale.Online.Question,
    answer: locale.Online.Answer,
    textClass: "text-base uppercase font-bold italic text-cyan-500",
    themeClasses,
  });

  const offline = QuestionAnswerBox({
    icon: MapPin,
    iconColor: "text-emerald-500",
    borderClass: "border-emerald-500/20 bg-emerald-500/10",
    question: locale.Offline.Question,
    answer: locale.Offline.Answer,
    textClass: "text-base uppercase font-bold italic text-emerald-500",
    themeClasses,
  });

  const duels = QuestionAnswerBox({
    icon: Swords,
    iconColor: "text-violet-500",
    borderClass: "border-violet-500/20 bg-violet-500/10",
    question: locale.Duels.Question,
    answer: locale.Duels.Answer,
    textClass: "text-base uppercase font-bold italic text-violet-500",
    themeClasses,
  });

  const lobby = QuestionAnswerBox({
    icon: Users,
    iconColor: "text-fuchsia-500",
    borderClass: "border-fuchsia-500/20 bg-fuchsia-500/10",
    question: locale.Lobby.Question,
    answer: locale.Lobby.Answer,
    textClass: "text-base uppercase font-bold italic text-fuchsia-500",
    themeClasses,
  });

  const trial = QuestionAnswerBox({
    icon: Trophy,
    iconColor: "text-rose-500",
    borderClass: "border-rose-500/20 bg-rose-500/10",
    question: locale.Trial.Question,
    answer: locale.Trial.Answer,
    textClass: "text-base uppercase font-bold italic text-rose-500",
    themeClasses,
  });

  return (
    <div className="flex gap-4 items-start">
      <div className="w-[50%] flex flex-col gap-4">
        {howIsWorks}
        {online}
        {duels}
        {lobby}
      </div>
      <div className="w-[50%] flex flex-col gap-4">
        {generalActions}
        {offline}
        {trial}
      </div>
    </div>
  );
}

export default WidgetElectronicQueueHelpPage;
