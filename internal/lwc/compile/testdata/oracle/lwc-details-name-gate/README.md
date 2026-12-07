# LWC details name attribute gate

The captured bundle uses `name` on a `details` element. Native metadata deployment accepts it throughout APIs 50–68. Glade's module compiler rejects source APIs 58–66 because it gates that attribute until API 67, then accepts the bundle at 67–68. The 50–57 pairs are already assigned to the global LWC source API floor. No native acceptance boundary is observed in this window; Glade changes at 67. Native deployment and Glade module compilation are distinct routes. Native scratch cleanup was verified.
