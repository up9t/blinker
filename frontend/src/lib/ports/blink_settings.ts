export interface IBlinkSettings {
  eyeCloseThreshold: number;
  eyeOpenThreshold: number;
  blinkTimeoutMs: number;
  // off turns the blink reminder overlay off, blinks are still counted
  blinkReminderEnabled: boolean;
}

// mirrors DefaultBlinkSettings() in blink_settings.go
export const DEFAULT_BLINK_SETTINGS: IBlinkSettings = {
  eyeCloseThreshold: 0.525,
  eyeOpenThreshold: 0.5,
  blinkTimeoutMs: 1200,
  blinkReminderEnabled: true,
};

export interface IBlinkSettingsService {
  load(): Promise<IBlinkSettings>;
  save(settings: IBlinkSettings): Promise<IBlinkSettings>;
  reset(): Promise<IBlinkSettings>;
}
