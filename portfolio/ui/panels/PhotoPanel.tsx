import { useRef, useState } from 'react';
import { apiUpload, Button, Can, Section, useAction } from '@plaguin/sdk';

const PHOTO_PATH = '/portfolio/photo';

/** The picture the site and both CVs show, with a button to replace it. */
export function PhotoPanel() {
  const picker = useRef<HTMLInputElement>(null);
  const [version, setVersion] = useState(0); // A new address after each upload, so the browser fetches the new picture
  const [missing, setMissing] = useState(false);
  const upload = useAction(
    (file: File) => {
      const body = new FormData();
      body.append('file', file);
      return apiUpload(PHOTO_PATH, body, () => {});
    },
    {
      success: 'Photo saved',
      failure: "Couldn't save the photo",
      onSuccess: () => {
        setMissing(false);
        setVersion(v => v + 1);
      },
    },
  );
  return (
    <Section
      title="Photo"
      actions={
        <Can permission="portfolio.photo.update">
          <input
            ref={picker}
            type="file"
            accept="image/jpeg"
            aria-label="Choose a JPEG photo"
            hidden
            onChange={e => {
              const file = e.target.files?.[0];
              e.target.value = '';
              if (file) void upload.run(file);
            }}
          />
          <Button size="sm" loading={upload.pending} onClick={() => picker.current?.click()}>
            Upload JPEG
          </Button>
        </Can>
      }
    >
      {missing ? (
        <span className="muted">No photo yet. The site shows a placeholder.</span>
      ) : (
        <img src={`/api${PHOTO_PATH}?v=${version}`} alt="Current photo" width={120} onError={() => setMissing(true)} />
      )}
    </Section>
  );
}
