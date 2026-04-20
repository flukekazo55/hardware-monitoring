import { inject, Injectable } from '@angular/core';
import { Actions, createEffect, ofType } from '@ngrx/effects';
import { of } from 'rxjs';
import { catchError, map, switchMap, takeUntil } from 'rxjs/operators';
import { HardwareService } from '../../../services/hardware/hardware.service';
import {
  hardwareSnapshotReceived,
  hardwareStreamFailure,
  loadHardwareInfo,
  loadHardwareInfoFailure,
  loadHardwareInfoSuccess,
  startHardwareStream,
  stopHardwareStream,
} from './hardware.action';

@Injectable()
export class HardwareEffects {
  private actions$ = inject(Actions);
  private hardwareService = inject(HardwareService);

  loadHardwareInfo$ = createEffect(() =>
    this.actions$.pipe(
      ofType(loadHardwareInfo),
      switchMap(() =>
        this.hardwareService.getHardwareInfo().pipe(
          map((info) => loadHardwareInfoSuccess({ info })),
          catchError((error: unknown) =>
            of(loadHardwareInfoFailure({ error: getErrorMessage(error) })),
          ),
        ),
      ),
    ),
  );

  startHardwareStream$ = createEffect(() =>
    this.actions$.pipe(
      ofType(startHardwareStream),
      switchMap(() =>
        this.hardwareService.streamHardwareSnapshots().pipe(
          map((snapshot) => hardwareSnapshotReceived({ snapshot })),
          catchError((error: unknown) =>
            of(hardwareStreamFailure({ error: getErrorMessage(error) })),
          ),
          takeUntil(this.actions$.pipe(ofType(stopHardwareStream))),
        ),
      ),
    ),
  );
}

function getErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return 'Unknown error';
}
