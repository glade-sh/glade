@RestResource(urlMapping='/*')
global class G2PRoot {
    @HttpPatch global static void doPatch() { G2PEcho.echo(); }
}
