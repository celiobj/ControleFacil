import { CanActivate, Injectable, ServiceUnavailableException } from "@nestjs/common";

export function assertDocumentsAvailable(): void {
  throw new ServiceUnavailableException(
    "Documentos temporariamente indisponíveis neste backend",
  );
}

@Injectable()
export class DocumentsUnavailableGuard implements CanActivate {
  canActivate(): boolean {
    assertDocumentsAvailable();
    return false;
  }
}
