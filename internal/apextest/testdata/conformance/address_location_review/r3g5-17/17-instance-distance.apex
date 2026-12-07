Schema.Address parcel = new Schema.Address(Latitude=34, Longitude=-88);
return String.valueOf(parcel.getDistance(System.Location.newInstance(34, -88), 'mi'));
