import type { ReactNode } from "react";
import { classLabel, classLevels, type ClassLevel } from "../api";

const about: Record<ClassLevel, string> = {
  beginner: "コマンド1つで終わる基本",
  intermediate: "オプションやパイプを組み合わせる",
  advanced: "集計・自動化・仕組みの理解",
};

/** The three classes as radio buttons, with the numbers of each one. */
export function ClassPicker({ value, onChange, detail, disabled }: {
  value: ClassLevel; onChange: (l: ClassLevel) => void; detail: (l: ClassLevel) => ReactNode; disabled?: boolean;
}) {
  return (
    <fieldset className="classes" disabled={disabled}>
      <legend>クラスを選ぶ</legend>
      <div>
        {classLevels.map((l) => (
          <label key={l} className="class-option">
            <input type="radio" name="class" value={l} checked={value === l} onChange={() => onChange(l)} />
            <span className="name">{classLabel[l]}</span>
            <span className="about">{about[l]}</span>
            <span className="counts num">{detail(l)}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
