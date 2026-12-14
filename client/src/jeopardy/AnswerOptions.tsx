import React from 'react';

import { AudioPlayer, ImagePlayer, VideoPlayer } from 'components/Media';

export interface AnswerOption {
  label: string;
  text?: string | null;
  image?: string | null;
  audio?: string | null;
  video?: string | null;
  isCorrect: boolean;
}

export const hasAnswerOptions = (question: any): boolean => (question?.answerOptions?.length ?? 0) > 0;

const optionStyle = (highlight: boolean): React.CSSProperties => ({
  display: 'flex', alignItems: 'center', gap: 16, padding: 10, minHeight: 0, overflow: 'hidden',
  backgroundColor: highlight ? 'var(--bg-select)' : 'var(--bg-dark)',
  color: highlight ? 'var(--text-select)' : 'var(--text)',
});

const labelStyle: React.CSSProperties = { fontWeight: 'bold', flexShrink: 0 };

// Grid of select-type answer options. When `reveal` is set the correct options are highlighted.
export const AnswerOptionsGrid: React.FC<{
  game: { token: string };
  options: AnswerOption[];
  reveal: boolean;
  fontSize?: number;
  mediaHeight?: number | string;
}> = ({ game, options, reveal, fontSize = 32, mediaHeight = '18vh' }) => (
  <div style={{
    display: 'grid', gridTemplateColumns: 'repeat(2, minmax(0, 1fr))', gap: 10,
    width: '100%', padding: 10, fontSize,
  }}>
    {options.map((option) => (
      <div key={option.label} style={optionStyle(reveal && option.isCorrect)}>
        <span style={labelStyle}>{option.label}</span>
        {option.text && <span style={{ whiteSpace: 'pre-wrap' }}>{option.text}</span>}
        {option.image && (
          <ImagePlayer game={game} url={option.image} style={{ maxHeight: mediaHeight, width: 'auto' }} />
        )}
        {option.audio && <AudioPlayer controls game={game} url={option.audio} />}
        {option.video && (
          <VideoPlayer controls game={game} url={option.video} style={{ maxHeight: mediaHeight, width: 'auto' }} />
        )}
      </div>
    ))}
  </div>
);
