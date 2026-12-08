public class Pb_cmp_getGeocodeAccuracy {

    public static String run() {
        List<String> out = new List<String>();
        Schema.Address a = new Schema.Address(Street = 's', City = 'c', State = 'st', PostalCode = '12345', Country = 'US', Latitude = 1.5, Longitude = 2.5);
        out.add('getGeocodeAccuracy=' + a.getGeocodeAccuracy());

        return String.join(out, ';');
    }
}
