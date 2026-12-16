import { ChecklistsController } from "./checklists.controller";
import { ChecklistsService } from "./checklists.service";

describe("ChecklistsController", () => {
  it("uses the read-only checklist lookup for CONSULTA", () => {
    const service = { findForProperty: jest.fn(), ensure: jest.fn() };
    const controller = new ChecklistsController(service as unknown as ChecklistsService);
    controller.get("property-id", { user: { role: "CONSULTA" } });
    expect(service.findForProperty).toHaveBeenCalledWith("property-id");
    expect(service.ensure).not.toHaveBeenCalled();
  });

  it("preserves checklist initialization for INVESTIDOR", () => {
    const service = { findForProperty: jest.fn(), ensure: jest.fn() };
    const controller = new ChecklistsController(service as unknown as ChecklistsService);
    controller.get("property-id", { user: { role: "INVESTIDOR" } });
    expect(service.ensure).toHaveBeenCalledWith("property-id");
    expect(service.findForProperty).not.toHaveBeenCalled();
  });
});
