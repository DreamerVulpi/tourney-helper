
import { Image as ImageIcon, Settings, UserCog } from "lucide-react";
import { QuestionAnswerBox } from "./QuestionAnswerBox.jsx"

export function ProfilesHelpPage(locale, themeClasses) {
    const blueDesign = {
        iconColor: "text-blue-500",
        borderClass: "border-blue-500/20 bg-blue-500/10",
    }
    const amberDesign = {
        iconColor: "text-amber-500",
        borderClass: "border-amber-500/20 bg-amber-500/10",
    }
    const emeraldDesign = {
        iconColor: "text-emerald-500",
        borderClass: "border-emerald-500/20 bg-emerald-500/10",
    }

    const whatIsThis = QuestionAnswerBox(
        {
            icon: Settings,
            iconColor: blueDesign.iconColor,
            borderClass: blueDesign.borderClass,
            question: locale.WhatIsThis.Question,
            answer: locale.WhatIsThis.Answer,
            themeClasses: themeClasses
        }
    )

    const whatIsContent = QuestionAnswerBox(
        {
            icon: ImageIcon,
            iconColor: emeraldDesign.iconColor,
            borderClass: emeraldDesign.borderClass,
            question: locale.WhatIsContent.Question,
            answer: locale.WhatIsContent.Answer,
            themeClasses: themeClasses
        }
    )

    const whatCanDo = QuestionAnswerBox(
        {
            icon: UserCog,
            iconColor: amberDesign.iconColor,
            borderClass: amberDesign.borderClass,
            question: locale.WhatCanDo.Question,
            answer: locale.WhatCanDo.Answer,
            themeClasses: themeClasses  
        }
    )
    
    return (
        <div className="flex gap-4">
            <div className="w-[50%] flex flex-col gap-4">
                {whatIsThis}
                {whatIsContent}
            </div>
            <div className="w-[50%] flex flex-col gap-4">
                {whatCanDo}
            </div>
        </div>
    )
}

export default ProfilesHelpPage;