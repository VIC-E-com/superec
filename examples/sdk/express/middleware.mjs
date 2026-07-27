// Express adoption example: a validation middleware for .superec uploads.
// In production, wire `superecMiddleware` into an Express app at the route
// that receives SUPEREC documents. The middleware parses and validates the
// incoming body, attaches the document and summary to the request, and
// rejects invalid documents with a structured 400 response carrying the
// stable ValidationError code and path.

import { parse, inspect } from "../../typescript/dist/src/index.js";

/**
 * @typedef {{ document: unknown, summary: unknown }} SuperecRequest
 * Express-compatible middleware factory.
 * @returns {(req: SuperecRequest, res: { status: (n: number) => { json: (b: unknown) => void } }, next: () => void) => void}
 */
export function superecMiddleware() {
  return (req, res, next) => {
    const body = req.body ?? req.superecRaw;
    if (!body || typeof body !== "string") {
      res.status(400).json({ error: "superec middleware requires req.body as a SUPEREC document string" });
      return;
    }
    try {
      const document = parse(body);
      const summary = inspect(document);
      req.document = document;
      req.summary = summary;
      next();
    } catch (error) {
      res.status(400).json({
        error: "invalid SUPEREC document",
        code: error.code,
        path: error.path,
        message: error.message,
      });
    }
  };
}