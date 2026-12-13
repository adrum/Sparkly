import { IconDownload } from '@tabler/icons-react';
import { HttpError, sendJson } from '@/lib/http';
import { notInstallableReason } from '@/lib/sparkly';
import { store as installStore } from '@/routes/install';
import { Button, Tooltip } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useState } from 'react';

type InstallResponse = {
  installUrl: string;
  downloadUrl: string;
  requiresHttps: boolean;
  kind: 'itms-services' | 'download';
};

export function InstallButton({
  build,
  deviceId,
  fullWidth = false,
}: {
  build: App.Data.Sparkly.BuildData;
  deviceId?: number | null;
  fullWidth?: boolean;
}) {
  const [busy, setBusy] = useState(false);

  const blockedReason = notInstallableReason(build);

  async function install() {
    setBusy(true);

    try {
      const result = await sendJson<InstallResponse>(
        'POST',
        installStore.url(build.id),
        { device_id: deviceId ?? null },
      );

      if (result.requiresHttps) {
        notifications.show({
          color: 'red',
          title: 'HTTPS required',
          message:
            'iOS will not install from an insecure origin. Serve this site over HTTPS.',
        });

        return;
      }

      if (result.kind === 'itms-services') {
        notifications.show({
          title: 'Installing',
          message:
            'Confirm the prompt, then watch your home screen for the install to finish.',
        });
      }

      /**
       * `itms-services://` has to be a real navigation — iOS ignores it from
       * `window.open`, and a fetch would never reach `installd`.
       */
      window.location.href = result.installUrl;
    } catch (error) {
      notifications.show({
        color: 'red',
        title: 'Could not install',
        message:
          error instanceof HttpError ? error.message : 'Something went wrong.',
      });
    } finally {
      setBusy(false);
    }
  }

  if (blockedReason) {
    return (
      <Tooltip label={blockedReason} multiline w={240} withArrow>
        <Button
          variant="default"
          disabled
          fullWidth={fullWidth}
          data-disabled
          leftSection={<IconDownload className="size-3.5" />}
        >
          Not installable
        </Button>
      </Tooltip>
    );
  }

  return (
    <Button
      onClick={install}
      loading={busy}
      fullWidth={fullWidth}
      leftSection={<IconDownload className="size-3.5" />}
    >
      Install
    </Button>
  );
}
