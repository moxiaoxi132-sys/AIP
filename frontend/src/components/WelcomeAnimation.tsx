import React, { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { env } from '../config/env';

interface WelcomeAnimationProps {
  onComplete: () => void;
}

const BOOT_LINES = [
  '> INIT AIP TACTICAL CORE ............ OK',
  '> LOAD RED-TEAM MODULES ............. OK',
  '> LINK SECURE CHANNEL ............... OK',
  '> SYSTEM READY // MODE: OFFENSIVE',
];

const WelcomeAnimation: React.FC<WelcomeAnimationProps> = ({ onComplete }) => {
  const { t } = useTranslation();
  const [isVisible, setIsVisible] = useState(true);
  const [bootCount, setBootCount] = useState(0);

  useEffect(() => {
    const timers: ReturnType<typeof setTimeout>[] = [];
    BOOT_LINES.forEach((_, i) => {
      timers.push(setTimeout(() => setBootCount(i + 1), 180 + i * 260));
    });
    timers.push(setTimeout(() => setIsVisible(false), 2200));
    timers.push(setTimeout(() => onComplete(), 2700));
    return () => timers.forEach(clearTimeout);
  }, [onComplete]);

  return (
    <div
      className={`fixed inset-0 z-50 flex items-center justify-center transition-opacity duration-500 ${
        isVisible ? 'opacity-100' : 'opacity-0'
      }`}
      style={{
        background:
          'radial-gradient(ellipse 55% 45% at 50% 45%, #0d1a2e 0%, #060b14 60%, #03060c 100%)',
      }}
    >
      {/* 网格 + 扫描线 */}
      <div className="absolute inset-0 overflow-hidden" style={{ zIndex: 0 }}>
        <div
          className="absolute inset-0"
          style={{
            backgroundImage:
              'linear-gradient(rgba(53,214,255,.06) 1px, transparent 1px), linear-gradient(90deg, rgba(53,214,255,.06) 1px, transparent 1px)',
            backgroundSize: '44px 44px',
          }}
        />
        <div
          className="absolute inset-0"
          style={{
            background:
              'radial-gradient(ellipse 60% 45% at 10% 10%, rgba(255,70,70,.14), transparent 70%), radial-gradient(ellipse 60% 45% at 90% 90%, rgba(47,123,255,.18), transparent 70%)',
          }}
        />
        <div
          className="absolute left-0 right-0"
          style={{
            height: 120,
            background: 'linear-gradient(180deg, transparent, rgba(53,214,255,.08), transparent)',
            animation: 'aipBootSweep 1.6s linear infinite',
          }}
        />
      </div>

      {/* 中央 boot 内容 */}
      <main className="relative z-10 flex flex-col items-center justify-center w-full px-8 select-none">
        <div style={{ animation: 'aipBootReveal .7s cubic-bezier(.2,.8,.2,1) both' }}>
          <div
            style={{
              fontFamily: 'ui-monospace, Menlo, monospace',
              fontSize: 11,
              letterSpacing: '.32em',
              color: '#35d6ff',
              textAlign: 'center',
              marginBottom: 14,
              opacity: .85,
            }}
          >
            ◆ AI RED-TEAM // BREACH CONSOLE ◆
          </div>
          <div
            className="aip-boot-brand"
            style={{
              fontFamily: 'tencentSans',
              fontSize: 'clamp(64px, 12vw, 150px)',
              fontWeight: 900,
              lineHeight: 1,
              letterSpacing: '.04em',
              textAlign: 'center',
            }}
          >
            AIP
          </div>
          <div
            style={{
              textAlign: 'center',
              fontFamily: 'ui-monospace, Menlo, monospace',
              fontSize: 'clamp(10px, 1.4vw, 14px)',
              letterSpacing: '.22em',
              color: '#8fa8c4',
              marginTop: 10,
            }}
          >
            AI-PWN // TACTICAL OFFENSIVE FRAMEWORK
          </div>
        </div>

        {/* 启动日志 */}
        <div
          style={{
            marginTop: 34,
            width: 'min(440px, 80vw)',
            fontFamily: 'ui-monospace, Menlo, monospace',
            fontSize: 11,
            lineHeight: 1.9,
            color: '#7fe0ff',
          }}
        >
          {BOOT_LINES.slice(0, bootCount).map((line, i) => (
            <div key={i} style={{ animation: 'aipBootLine .3s ease both' }}>
              {line}
            </div>
          ))}
          <div style={{ marginTop: 8, height: 2, background: 'rgba(53,214,255,.15)' }}>
            <div
              style={{
                height: '100%',
                width: `${(bootCount / BOOT_LINES.length) * 100}%`,
                background: 'linear-gradient(90deg, #ff4646, #35d6ff)',
                boxShadow: '0 0 10px #35d6ff',
                transition: 'width .25s ease',
              }}
            />
          </div>
        </div>
      </main>

      <style>{`
        .aip-boot-brand {
          background: linear-gradient(100deg, #ff3b5c 0%, #ff6b4a 26%, #eaf3ff 50%, #35d6ff 74%, #2f7bff 100%);
          -webkit-background-clip: text;
          background-clip: text;
          color: transparent;
          filter: drop-shadow(0 0 30px rgba(53,214,255,.35)) drop-shadow(0 0 50px rgba(255,70,70,.2));
        }
        @keyframes aipBootReveal {
          from { opacity: 0; transform: translateY(16px) scale(.97); filter: blur(10px); }
          to { opacity: 1; transform: none; filter: none; }
        }
        @keyframes aipBootLine {
          from { opacity: 0; transform: translateX(-8px); }
          to { opacity: 1; transform: none; }
        }
        @keyframes aipBootSweep {
          from { transform: translateY(-140px); }
          to { transform: translateY(100vh); }
        }
      `}</style>
    </div>
  );
};

export default WelcomeAnimation;
